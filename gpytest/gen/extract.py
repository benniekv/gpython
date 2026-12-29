#!/usr/bin/env python3.15
# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

"""Reverse-engineer CPython v3.15.2 test modules into the spec tree and into
the machine-readable manifests the Go harness reads.

The oracle is CPython v3.15.2: the source tree at tag v3.15.2 and an
interpreter built from it.  This script runs under that interpreter (its ast
module parses the 3.15.2 files) and does two things per selected test module:

  1. It reads every test class and test method with ast: identity, source line
     range, decorators, skip guards, resources, and every assert call with its
     arguments (the inputs and the expected value or exception).
  2. It runs the module under the oracle interpreter and records each test
     case outcome (pass, skip, fail, error, expectedFailure).

Outputs, under --out:

  data/<module>.json       machine-readable manifest (specs ->
                           gpytest Go harness)
  modules/<module>.md      one spec file per test module, with the complete
                           table of every test case
  05-test-suite-inventory.md   the census of all Lib/test modules
  data/index.json          the module summaries

Usage:
  python3.15 gpytest/gen/extract.py \
      --cpython-root /path/to/cpython-v3.15.2 \
      --python /path/to/python3.15 \
      --out specs/04-cpython-testing
"""

import argparse
import ast
import hashlib
import json
import os
import re
import subprocess
import sys
import tempfile
from pathlib import Path

# The modules this pass covers (decision 5, option B): the 11 stdlib modules
# gpython ships today, plus the language-core test modules.
STDLIB_MODULES = [
    "test_array", "test_binascii", "test_builtin", "test_glob",
    "test_marshal", "test_math", "test_os", "test_string", "test_sys",
    "test_tempfile", "test_time",
]
CORE_MODULES = [
    "test_compile", "test_syntax", "test_grammar", "test_ast", "test_code",
    "test_tokenize", "test_dis", "test_peepholer",
    "test_exception_variations", "test_symtable", "test_unparse",
    "test_fstring",
]

GUARD_RE = re.compile(
    r"(skip|requires|cpython_only|impl_detail|expectedFailure|thread_unsafe|"
    r"no_tracing|refcount_test|bigmemtest|nomemtest|bigaddrspacetest|"
    r"run_with_|system_must_validate_cert|suppress|anticipate_failure)"
)
ASSERT_WALK_LIMIT = 400  # characters of one rendered assert
RESOURCE_CALLS = {
    "requires": None,
    "requires_resource": None,
    "requires_zlib": "zlib",
    "requires_gzip": "gzip",
    "requires_bz2": "bz2",
    "requires_lzma": "lzma",
    "requires_zstd": "zstd",
    "requires_working_socket": "socket",
}


def sha256_file(path):
    h = hashlib.sha256()
    with open(path, "rb") as fh:
        h.update(fh.read())
    return h.hexdigest()


def one_line(text, limit):
    text = re.sub(r"\s+", " ", text).strip()
    if len(text) > limit:
        text = text[: limit - 3] + "..."
    return text.replace("|", "\\|")


def render(node):
    try:
        return one_line(ast.unparse(node), ASSERT_WALK_LIMIT)
    except Exception:
        return "<unparsable>"


def is_testcase_class(node, class_map, seen=None):
    """True if the class derives from a TestCase, directly or through a
    mixin defined in the same module."""
    if seen is None:
        seen = set()
    if node.name in seen:
        return False
    seen.add(node.name)
    for base in node.bases:
        name = ast.unparse(base)
        leaf = name.rsplit(".", 1)[-1]
        if leaf.endswith("TestCase"):
            return True
        parent = class_map.get(name) or class_map.get(leaf)
        if parent is not None and parent is not node:
            if is_testcase_class(parent, class_map, seen):
                return True
    return False


def mro_local(node, class_map, seen=None):
    """Depth-first, left-to-right base order, local classes only."""
    if seen is None:
        seen = set()
    if node.name in seen:
        return []
    seen.add(node.name)
    order = [node]
    for base in node.bases:
        name = ast.unparse(base)
        parent = class_map.get(name) or class_map.get(name.rsplit(".", 1)[-1])
        if parent is not None:
            for item in mro_local(parent, class_map, seen):
                if item not in order:
                    order.append(item)
    return order


def collect_guards_and_resources(fn):
    """Return (guards, resources) from decorators and from the method body."""
    guards = []
    resources = []
    for dec in fn.decorator_list:
        text = render(dec)
        if GUARD_RE.search(text):
            guards.append(text)
            for res in re.findall(r"""requires\(\s*["']([^"']+)["']""", text):
                if res not in resources:
                    resources.append(res)
            m = re.search(r"requires_(\w+)", text)
            if m and m.group(1) in ("zlib", "gzip", "bz2", "lzma", "zstd"):
                resources.append(m.group(1))
    for node in ast.walk(fn):
        if not isinstance(node, ast.Call):
            continue
        func = node.func
        leaf = func.attr if isinstance(func, ast.Attribute) else (
            func.id if isinstance(func, ast.Name) else "")
        if leaf in ("skipTest", "skipIf", "skipUnless", "skip"):
            guards.append(render(node))
        elif leaf in RESOURCE_CALLS:
            text = render(node)
            guards.append(text)
            fixed = RESOURCE_CALLS[leaf]
            if fixed and fixed not in resources:
                resources.append(fixed)
            if isinstance(node.args, list) and node.args:
                arg0 = node.args[0]
                if isinstance(arg0, ast.Constant) and isinstance(arg0.value, str):
                    if arg0.value not in resources:
                        resources.append(arg0.value)
        elif leaf in ("SkipTest", "TestFailed", "TestDidNotRun"):
            guards.append(render(node))
    return guards, resources


def collect_asserts(fn):
    """Return the rendered assert calls of a method, in source order."""
    asserts = []
    subtests = 0
    for node in ast.walk(fn):
        if isinstance(node, ast.Attribute) and node.attr == "subTest":
            subtests += 1
        if not isinstance(node, ast.Call):
            continue
        func = node.func
        if isinstance(func, ast.Attribute) and func.attr.startswith("assert"):
            asserts.append((node.lineno, render(node)))
        elif isinstance(func, ast.Attribute) and func.attr == "fail":
            asserts.append((node.lineno, render(node)))
        elif isinstance(func, ast.Name) and (
                func.id.startswith("check_") or func.id == "assert_python_ok"
                or func.id == "assert_python_failure"):
            asserts.append((node.lineno, render(node)))
    asserts.sort(key=lambda item: item[0])
    return [text for _, text in asserts], subtests


def module_files(test_dir, name):
    path = test_dir / name
    if path.is_dir():
        files = sorted(p for p in path.rglob("*.py"))
    else:
        files = [test_dir / (name + ".py")]
    return files


def dotted_names(test_dir, name):
    """The dotted test module names the oracle runner loads."""
    path = test_dir / name
    if path.is_dir():
        names = []
        for f in sorted(path.glob("test_*.py")):
            names.append("test.%s.%s" % (name, f.stem))
        return names
    return ["test.%s" % name]


def capture_outcomes(python, cpython_root, dotted, workdir):
    out_json = os.path.join(workdir, dotted.replace(".", "_") + ".json")
    runner = str(Path(__file__).resolve().parent / "oracle_runner.py")
    proc = subprocess.run(
        [python, runner, dotted, out_json],
        cwd=str(cpython_root), capture_output=True, text=True, timeout=1800,
    )
    if not os.path.exists(out_json):
        return {"import_error": "runner produced no output: rc=%d %s" % (
            proc.returncode, (proc.stderr or "")[-400:])}
    with open(out_json, encoding="utf-8") as fh:
        return json.load(fh)


def phase_map(gpython_root):
    """module name -> phase number, parsed from IMPLEMENTATION_PLAN.md."""
    plan = Path(gpython_root) / "IMPLEMENTATION_PLAN.md"
    mapping = {}
    current = None
    if not plan.exists():
        return mapping
    for line in plan.read_text(encoding="utf-8").splitlines():
        m = re.match(r"^### Phase (\d+) - ", line)
        if m:
            current = int(m.group(1))
            continue
        if current is None:
            continue
        if line.startswith("- Modules:") or line.startswith("- Go accelerator"):
            for token in re.findall(r"`([^`]+)`", line):
                mapping.setdefault(token, current)
            for token in re.findall(r",\s*([A-Za-z_][A-Za-z0-9_.]*)", line):
                mapping.setdefault(token, current)
    return mapping


def find_phase(mapping, name):
    target = name[len("test_"):] if name.startswith("test_") else name
    for key in (target, target.replace("_", ".")):
        if key in mapping:
            return mapping[key]
    return None


def analyse_tree(text):
    """Return (classes, cases) for one module source, mixins resolved."""
    tree = ast.parse(text)
    class_nodes = [n for n in tree.body if isinstance(n, ast.ClassDef)]
    class_map = {n.name: n for n in class_nodes}
    classes = []
    cases = []
    for node in class_nodes:
        if not is_testcase_class(node, class_map):
            continue
        decided = {}
        for cls in mro_local(node, class_map):
            defs = {}
            assigned = set()
            for item in cls.body:
                if isinstance(item, (ast.FunctionDef, ast.AsyncFunctionDef)) \
                        and item.name.startswith("test"):
                    defs[item.name] = item
                elif isinstance(item, ast.Assign):
                    for target in item.targets:
                        if isinstance(target, ast.Name) and \
                                target.id.startswith("test"):
                            assigned.add(target.id)
                elif isinstance(item, ast.AnnAssign) and \
                        isinstance(item.target, ast.Name) and \
                        item.target.id.startswith("test"):
                    assigned.add(item.target.id)
            for name, fn in defs.items():
                if name not in decided:
                    decided[name] = (cls, fn)
            for name in assigned:
                # `test_x = None` in a subclass disables the inherited test.
                if name not in decided or decided[name][1] is not None:
                    decided[name] = (cls, None)
        resolved = {k: v for k, v in decided.items() if v[1] is not None}
        if not resolved:
            continue
        methods = sorted(resolved, key=lambda n: (
            resolved[n][1].lineno, resolved[n][0].lineno, n))
        for mname in methods:
            owner, item = resolved[mname]
            guards, resources = collect_guards_and_resources(item)
            asserts, subtests = collect_asserts(item)
            start = min([item.lineno] + [d.lineno for d in item.decorator_list])
            cases.append({
                "class": node.name,
                "method": mname,
                "defined_in": owner.name,
                "line_start": start,
                "line_end": item.end_lineno,
                "decorators": [render(d) for d in item.decorator_list],
                "guards": guards,
                "resources": resources,
                "asserts": asserts,
                "subtests": subtests,
                "is_async": isinstance(item, ast.AsyncFunctionDef),
            })
        classes.append({
            "name": node.name,
            "bases": [render(b) for b in node.bases],
            "line_start": node.lineno,
            "line_end": node.end_lineno,
            "cases": methods,
        })
    return classes, cases


def analyse_file(test_dir, path, cpython_root, dotted):
    text = path.read_text(encoding="utf-8")
    rel = str(path.relative_to(cpython_root))
    classes, cases = analyse_tree(text)
    for case in cases:
        case["module_file"] = rel
        if dotted is not None:
            case["id"] = "%s.%s.%s" % (dotted, case["class"], case["method"])
    return rel, len(text.splitlines()), sha256_file(path), classes, cases


def dotted_for_file(test_dir, name, path):
    """The dotted test module a file belongs to, or None for a helper."""
    root = test_dir / name
    if root.is_dir():
        if path.name.startswith("test_") and path.parent == root:
            return "test.%s.%s" % (name, path.stem)
        return None
    return "test.%s" % name


def route_for(group, case):
    if group == "core":
        return "go-internals"
    joined = " ".join(case["decorators"])
    if "cpython_only" in joined or "impl_detail" in joined:
        return "go-internals"
    return "unmodified"


def process_module(test_dir, name, group, cpython_root, python, workdir,
                   phases, recreated=None):
    files = module_files(test_dir, name)
    file_info = []
    all_classes = []
    all_cases = []
    for path in files:
        dotted = dotted_for_file(test_dir, name, path)
        rel, lines, digest, classes, cases = analyse_file(
            test_dir, path, cpython_root, dotted)
        file_info.append({"path": rel, "lines": lines, "sha256": digest})
        all_classes.extend(classes)
        all_cases.extend(cases)

    outcomes = {}
    import_errors = []
    module_skips = {}
    for dotted in dotted_names(test_dir, name):
        got = capture_outcomes(python, cpython_root, dotted, workdir)
        if "import_error" in got:
            import_errors.append("%s: %s" % (dotted, got["import_error"]))
            continue
        if "module_skip" in got:
            module_skips[dotted] = got["module_skip"]
            continue
        for tid, value in got.get("cases", {}).items():
            outcomes[tid] = value

    # Match each case to its oracle outcome: by full id first, then by the
    # class.method suffix for a case that has no file-level dotted module.
    for case in all_cases:
        hit = outcomes.get(case.get("id", ""))
        if hit is None:
            suffix = "%s.%s" % (case["class"], case["method"])
            for tid, value in outcomes.items():
                if tid.endswith("." + suffix) or tid.endswith("." + suffix + "()"):
                    hit = value
                    break
        if hit is None:
            dotted = case.get("id", "").rsplit(".", 2)[0]
            if dotted in module_skips:
                case["oracle_outcome"] = "module_skip"
                case["oracle_text"] = module_skips[dotted]
            else:
                case["oracle_outcome"] = "unknown"
                case["oracle_text"] = ""
        else:
            case["oracle_outcome"] = hit.get("outcome", "unknown")
            case["oracle_text"] = hit.get("text", "")
        case["route"] = route_for(group, case)
        case["state"] = "Done" if recreated and case.get("id") in recreated \
            else "Not started"

    phase = find_phase(phases, name)
    summary = {"classes": len(all_classes), "cases": len(all_cases)}
    counts = {}
    for case in all_cases:
        counts[case["oracle_outcome"]] = counts.get(case["oracle_outcome"], 0) + 1
    summary["outcomes"] = counts
    resources = sorted({r for case in all_cases for r in case["resources"]})

    manifest = {
        "module": name,
        "group": group,
        "oracle": "cpython-v3.15.2",
        "source": {
            "files": file_info,
            "lines": sum(f["lines"] for f in file_info),
            "dotted_modules": dotted_names(test_dir, name),
        },
        "import_errors": import_errors,
        "module_skips": module_skips,
        "blocked_by": ("phase %d" % phase) if phase is not None else (
            "now" if group == "stdlib" else "Part D"),
        "summary": summary,
        "resources": resources,
        "classes": all_classes,
        "cases": all_cases,
    }
    return manifest


def write_module_spec(out_dir, manifest):
    name = manifest["module"]
    lines = []
    lines.append("# %s - CPython v3.15.2 test module" % name)
    lines.append("")
    lines.append("Generated by `gpytest/gen/extract.py` from CPython v3.15.2. "
                 "The machine-readable form of this table is "
                 "`data/%s.json`, which is what the Go harness reads." % name)
    lines.append("")
    lines.append("## Sources")
    lines.append("")
    for f in manifest["source"]["files"]:
        lines.append("- `%s` (%d lines, sha256 `%s`)" % (
            f["path"], f["lines"], f["sha256"]))
    lines.append("- Dotted modules loaded under the oracle: %s" % ", ".join(
        "`%s`" % d for d in manifest["source"]["dotted_modules"]))
    if manifest["import_errors"]:
        lines.append("- Import errors under the oracle: %s" % "; ".join(
            one_line(e, 200) for e in manifest["import_errors"]))
    if manifest.get("module_skips"):
        lines.append("- Modules skipped at import under the oracle: %s" % "; ".join(
            "`%s` (%s)" % (k, one_line(v, 120))
            for k, v in manifest["module_skips"].items()))
    lines.append("")
    lines.append("## Counts")
    lines.append("")
    lines.append("| Measure | Value |")
    lines.append("|---|---|")
    lines.append("| Source lines | %d |" % manifest["source"]["lines"])
    lines.append("| Test classes | %d |" % manifest["summary"]["classes"])
    lines.append("| Test cases | %d |" % manifest["summary"]["cases"])
    for outcome, count in sorted(manifest["summary"]["outcomes"].items()):
        lines.append("| Oracle outcome: %s | %d |" % (outcome, count))
    lines.append("| Resources named | %s |" % (
        ", ".join("`%s`" % r for r in manifest["resources"]) or "none"))
    lines.append("| Unblocked by | %s |" % manifest["blocked_by"])
    lines.append("")
    lines.append("## The test cases")
    lines.append("")
    lines.append("Route values: `unmodified` means the case runs unchanged "
                 "under the ported unittest harness; `go-internals` means it "
                 "probes interpreter internals and is recreated as a Go test. "
                 "State is kept current as cases land.")
    lines.append("")
    lines.append("| Class | Method | File:lines | Guards and skip conditions | "
                 "Resources | Inputs and expected | Oracle | Route | State |")
    lines.append("|---|---|---|---|---|---|---|---|---|")
    for case in manifest["cases"]:
        guards = "; ".join(case["guards"]) or "-"
        res = ", ".join(case["resources"]) or "-"
        asserts = "; ".join(case["asserts"]) or "-"
        if len(asserts) > 260:
            asserts = asserts[:257] + "..."
        if case["subtests"]:
            asserts = asserts + " (%d subTest)" % case["subtests"]
        oracle = case["oracle_outcome"]
        if case["oracle_text"]:
            oracle = "%s: %s" % (oracle, one_line(case["oracle_text"], 60))
        lines.append("| %s | `%s` | %s:%d-%d | %s | %s | %s | %s | %s | %s |" % (
            case["class"], case["method"],
            Path(case["module_file"]).name, case["line_start"],
            case["line_end"], one_line(guards, 120), one_line(res, 40),
            one_line(asserts, 300), one_line(oracle, 100), case["route"],
            case["state"]))
    lines.append("")
    (out_dir / "modules").mkdir(parents=True, exist_ok=True)
    (out_dir / "modules" / (name + ".md")).write_text(
        "\n".join(lines) + "\n", encoding="utf-8")


def census(test_dir, cpython_root, phases, selected):
    entries = []
    for path in sorted(test_dir.iterdir()):
        if path.is_file() and path.name.startswith("test_") and \
                path.suffix == ".py":
            stem = path.stem
        elif path.is_dir() and path.name.startswith("test_"):
            stem = path.name
        else:
            continue
        files = module_files(test_dir, stem)
        total_lines = 0
        class_count = 0
        case_count = 0
        for f in files:
            try:
                text = f.read_text(encoding="utf-8")
            except UnicodeDecodeError:
                continue
            total_lines += len(text.splitlines())
            if f.name.startswith("test_"):
                try:
                    classes, cases = analyse_tree(text)
                except SyntaxError:
                    continue
                class_count += len(classes)
                case_count += len(cases)
        phase = find_phase(phases, stem)
        entries.append({
            "name": stem,
            "kind": "package" if path.is_dir() else "file",
            "files": len(files),
            "lines": total_lines,
            "classes": class_count,
            "cases": case_count,
            "phase": phase,
            "selected": stem in selected,
        })
    return entries


def write_inventory(out_dir, entries, total_repo_cases):
    lines = []
    lines.append("# 05 - The CPython v3.15.2 test-suite inventory")
    lines.append("")
    lines.append("Generated by `gpytest/gen/extract.py` from the CPython "
                 "v3.15.2 tree (`Lib/test`). One row per top-level test "
                 "module: a `test_*.py` file or a `test_*` package.")
    lines.append("")
    lines.append("## Counts")
    lines.append("")
    files = sum(1 for e in entries if e["kind"] == "file")
    pkgs = sum(1 for e in entries if e["kind"] == "package")
    lines.append("| Measure | Value |")
    lines.append("|---|---|")
    lines.append("| Top-level test modules | %d |" % len(entries))
    lines.append("| Single-file modules | %d |" % files)
    lines.append("| Package modules | %d |" % pkgs)
    lines.append("| Total lines | %d |" % sum(e["lines"] for e in entries))
    lines.append("| Test classes | %d |" % sum(e["classes"] for e in entries))
    lines.append("| Test cases | %d |" % total_repo_cases)
    lines.append("| Selected for this pass | %d |" % sum(
        1 for e in entries if e["selected"]))
    lines.append("")
    lines.append("## Modules")
    lines.append("")
    lines.append("| Module | Kind | Files | Lines | Classes | Cases | "
                 "Unblocked by | In this pass |")
    lines.append("|---|---|---|---|---|---|---|---|")
    for e in entries:
        phase = ("phase %d" % e["phase"]) if e["phase"] is not None else "-"
        lines.append("| `%s` | %s | %d | %d | %d | %d | %s | %s |" % (
            e["name"], e["kind"], e["files"], e["lines"], e["classes"],
            e["cases"], phase, "yes" if e["selected"] else "no"))
    lines.append("")
    (out_dir / "05-test-suite-inventory.md").write_text(
        "\n".join(lines) + "\n", encoding="utf-8")


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--cpython-root", required=True)
    ap.add_argument("--python", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--gpython-root", default=str(Path(__file__).resolve()
                                                 .parents[2]))
    ap.add_argument("--only", default="")
    args = ap.parse_args()

    cpython_root = Path(args.cpython_root).resolve()
    out_dir = Path(args.out).resolve()
    test_dir = cpython_root / "Lib" / "test"
    phases = phase_map(args.gpython_root)
    (out_dir / "data").mkdir(parents=True, exist_ok=True)

    selection = [(m, "stdlib") for m in STDLIB_MODULES] + \
                [(m, "core") for m in CORE_MODULES]
    if args.only:
        wanted = set(args.only.split(","))
        selection = [item for item in selection if item[0] in wanted]

    index = []
    recreated_path = out_dir / "data" / "recreated.json"
    recreated = set()
    if recreated_path.exists():
        with open(recreated_path, encoding="utf-8") as fh:
            recreated = set(json.load(fh))
    with tempfile.TemporaryDirectory(prefix="gpytest-oracle-") as workdir:
        for name, group in selection:
            manifest = process_module(
                test_dir, name, group, cpython_root, args.python, workdir,
                phases, recreated)
            with open(out_dir / "data" / (name + ".json"), "w",
                      encoding="utf-8") as fh:
                json.dump(manifest, fh, indent=1, sort_keys=True)
                fh.write("\n")
            write_module_spec(out_dir, manifest)
            index.append({
                "module": name, "group": group,
                "cases": manifest["summary"]["cases"],
                "outcomes": manifest["summary"]["outcomes"],
                "blocked_by": manifest["blocked_by"],
            })
            print("%-28s cases=%-4d %s" % (
                name, manifest["summary"]["cases"],
                manifest["summary"]["outcomes"]))

    with open(out_dir / "data" / "index.json", "w", encoding="utf-8") as fh:
        json.dump(index, fh, indent=1, sort_keys=True)
        fh.write("\n")

    selected = {name for name, _ in selection}
    entries = census(test_dir, cpython_root, phases, selected)
    write_inventory(out_dir, entries,
                    sum(e["cases"] for e in entries))
    print("inventory: %d modules, %d cases" % (
        len(entries), sum(e["cases"] for e in entries)))


if __name__ == "__main__":
    main()
