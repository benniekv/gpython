#!/usr/bin/env python3.15
# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

"""Generate the recreated Go test tables from the CPython v3.15.2 test cases.

Reads the manifests in specs/04-cpython-testing/data (one per test module) and
the CPython v3.15.2 test sources, and for every test case whose oracle outcome
is 'pass' extracts the assertions that can be evaluated on their own:

  * both sides of the assertion are expressions over names bound by the test
    module's own imports (stdlib imports only, not unittest or test.support)
    or builtins;

  * the assertion is one of equal, notequal, true, false, isnone, isnotnone,
    in, notin, or assertRaises(Exc, callable, *args).

Each extracted assertion becomes a gpytest.Case in a Go table
gpytest/cases_<module>_test.go. The rest of the case is not recreated in this
pass and stays 'Not started' in the spec table.

Usage (run by the CPython v3.15.2 interpreter):
  python3.15 gpytest/gen/make_go_cases.py \
      --cpython-root /path/to/cpython-v3.15.2 \
      --data specs/04-cpython-testing/data \
      --out gpytest
"""

import argparse
import ast
import builtins
import json
import os
import re
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
import extract  # noqa: E402  (the class resolver is shared with the spec generator)

BUILTIN_NAMES = set(dir(builtins)) | {"None", "True", "False"}
HARNESS_PREFIXES = ("test", "unittest")
UNSAFE_NODES = (ast.Lambda, ast.ListComp, ast.SetComp, ast.DictComp,
                ast.GeneratorExp, ast.NamedExpr, ast.Await, ast.Yield,
                ast.YieldFrom)
QUOTE_JSON = json.dumps


def go_str(text):
    """A Go string literal for text, or None when text holds a lone
    surrogate (a Python escape that a Go string cannot carry)."""
    out = ['"']
    for ch in text:
        code = ord(ch)
        if 0xD800 <= code <= 0xDFFF:
            return None
        if ch == '"':
            out.append('\\"')
        elif ch == "\\":
            out.append("\\\\")
        elif code == 10:
            out.append("\\n")
        elif code == 9:
            out.append("\\t")
        elif code == 13:
            out.append("\\r")
        elif 32 <= code < 127:
            out.append(ch)
        elif code <= 0xFFFF:
            out.append("\\u%04x" % code)
        else:
            out.append("\\U%08x" % code)
    out.append('"')
    return "".join(out)


def go_strings(items):
    quoted = [go_str(i) for i in items]
    if any(q is None for q in quoted):
        return None
    return "[]string{" + ", ".join(quoted) + "}"


def module_imports(tree):
    """bound name -> import statement text, harness imports excluded."""
    mapping = {}
    order = []
    for node in tree.body:
        if isinstance(node, ast.Import):
            names = [alias.name for alias in node.names]
            if all(any(n == p or n.startswith(p + ".") for p in HARNESS_PREFIXES)
                   for n in names):
                continue
            for alias in node.names:
                bound = alias.asname or alias.name.split(".")[0]
                text = ast.unparse(node)
                mapping[bound] = text
                order.append(text)
        elif isinstance(node, ast.ImportFrom):
            mod = node.module or ""
            if any(mod == p or mod.startswith(p + ".") for p in HARNESS_PREFIXES):
                continue
            text = ast.unparse(node)
            for alias in node.names:
                bound = alias.asname or alias.name
                mapping[bound] = text
                order.append(text)
    return mapping, order


def free_names(node):
    names = set()
    for sub in ast.walk(node):
        if isinstance(sub, UNSAFE_NODES):
            raise ValueError("unsafe node")
        if isinstance(sub, ast.Name) and isinstance(sub.ctx, ast.Load):
            names.add(sub.id)
    return names


def self_contained(node, import_bound):
    """True when the expression uses only imported names and builtins."""
    try:
        names = free_names(node)
    except ValueError:
        return False
    return names <= (set(import_bound) | BUILTIN_NAMES)


def imports_for(nodes, import_bound, import_lines):
    """The import statements (in source order) for the names the nodes use."""
    used = set()
    for node in nodes:
        try:
            used |= free_names(node)
        except ValueError:
            return None
    needed = {import_bound[n] for n in used if n in import_bound}
    return [line for line in import_lines if line in needed]


def call_name(node):
    """'assertEqual' for self.assertEqual(...), else None."""
    func = node.func
    if isinstance(func, ast.Attribute) and isinstance(func.value, ast.Name) \
            and func.value.id == "self" and func.attr.startswith("assert"):
        return func.attr
    return None


def build_case(case_id, span, op, imports, expr, want="", raises=""):
    q_case = go_str(case_id)
    q_span = go_str(span)
    q_expr = go_str(expr)
    q_imports = go_strings(imports)
    q_want = go_str(want) if want else ""
    q_raises = go_str(raises) if raises else ""
    if q_case is None or q_span is None or q_expr is None or \
            q_imports is None or (want and q_want is None) or \
            (raises and q_raises is None):
        return None
    fields = ["Case: " + q_case, "Span: " + q_span, "Op: " + op,
              "Imports: " + q_imports, "Expr: " + q_expr]
    if want:
        fields.append("Want: " + q_want)
    if raises:
        fields.append("Raises: " + q_raises)
    return "\t{" + ", ".join(fields) + "},"


def extract_cases_from_method(fn, import_bound, import_lines, case_id, span):
    """Yield (op, imports, expr, want, raises) for the methods's assertions."""
    results = []

    def consider(op, exprs, want="", raises=""):
        if not all(self_contained(e, import_bound) for e in exprs):
            return
        imports = imports_for(exprs, import_bound, import_lines)
        if imports is None:
            return
        results.append((op, imports, exprs, want, raises))

    class Visitor(ast.NodeVisitor):
        def visit_FunctionDef(self, node):
            # do not descend into nested functions
            if node is fn:
                self.generic_visit(node)

        visit_AsyncFunctionDef = visit_FunctionDef

        def visit_Call(self, node):
            name = call_name(node)
            if name is not None:
                args = node.args
                if name in ("assertEqual", "assertNotEqual") and \
                        len(args) == 2 and not node.keywords:
                    consider("OpEqual" if name == "assertEqual" else "OpNotEqual",
                             [args[0], args[1]], want=ast.unparse(args[1]))
                    ok = True
                    if name == "assertEqual" and ast.unparse(args[0]) != "":
                        pass
                if name in ("assertTrue", "assertFalse") and \
                        len(args) == 1 and not node.keywords:
                    consider("OpTrue" if name == "assertTrue" else "OpFalse",
                             [args[0]])
                if name in ("assertIsNone", "assertIsNotNone") and \
                        len(args) == 1 and not node.keywords:
                    consider("OpIsNone" if name == "assertIsNone"
                             else "OpIsNotNone", [args[0]])
                if name in ("assertIn", "assertNotIn") and \
                        len(args) == 2 and not node.keywords:
                    consider("OpIn" if name == "assertIn" else "OpNotIn",
                             [args[0], args[1]], want=ast.unparse(args[0]))
                if name == "assertRaises" and len(args) >= 2 and \
                        not node.keywords:
                    exc, target, rest = args[0], args[1], args[2:]
                    call = ast.Call(func=target, args=list(rest), keywords=[])
                    consider("OpRaises", [exc, call], raises=ast.unparse(exc))
            self.generic_visit(node)

    visitor = Visitor()
    visitor.visit(fn)

    # The Want side of equal/notequal/in/notin must also be self contained,
    # and for equal/notequal the first argument is the expression.
    out = []
    for op, imports, exprs, want, raises in results:
        if op in ("OpEqual", "OpNotEqual"):
            out.append((op, imports, ast.unparse(exprs[0]), want, raises))
        elif op in ("OpIn", "OpNotIn"):
            out.append((op, imports, ast.unparse(exprs[1]), want, raises))
        elif op == "OpRaises":
            out.append((op, imports, ast.unparse(exprs[1]), "", raises))
        else:
            out.append((op, imports, ast.unparse(exprs[0]), "", raises))
    return out


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--cpython-root", required=True)
    ap.add_argument("--data", required=True)
    ap.add_argument("--out", required=True)
    args = ap.parse_args()

    cpython_root = Path(args.cpython_root).resolve()
    data_dir = Path(args.data).resolve()
    out_dir = Path(args.out).resolve()
    recreated = {}
    report = []

    for manifest_path in sorted(data_dir.glob("test_*.json")):
        manifest = json.loads(manifest_path.read_text(encoding="utf-8"))
        module = manifest["module"]
        cases_by_id = {c.get("id"): c for c in manifest["cases"]}
        tables = []
        # parse each source file once
        parsed = {}
        for info in manifest["source"]["files"]:
            path = cpython_root / info["path"]
            text = path.read_text(encoding="utf-8")
            tree = ast.parse(text)
            import_bound, import_lines = module_imports(tree)
            fn_by_key = {}
            for node in tree.body:
                if isinstance(node, ast.ClassDef):
                    for item in node.body:
                        if isinstance(item, (ast.FunctionDef, ast.AsyncFunctionDef)):
                            fn_by_key[(node.name, item.name)] = item
            parsed[info["path"]] = (tree, import_bound, import_lines, fn_by_key)

        for case in manifest["cases"]:
            if case["oracle_outcome"] != "pass":
                continue
            key = (case["defined_in"], case["method"])
            path = case.get("module_file")
            if path not in parsed:
                continue
            _, import_bound, import_lines, fn_by_key = parsed[path]
            fn = fn_by_key.get(key)
            if fn is None:
                continue
            span = "%s:%d-%d" % (Path(path).name, case["line_start"],
                                 case["line_end"])
            case_id = case.get("id") or ("%s.%s.%s" % (
                module, case["class"], case["method"]))
            try:
                got = extract_cases_from_method(
                    fn, import_bound, import_lines, case_id, span)
            except Exception as exc:
                print("warning: %s: %s" % (case_id, exc), file=sys.stderr)
                got = []
            for op, imports, expr, want, raises in got:
                rendered = build_case(case_id, span, op, imports, expr,
                                      want, raises)
                if rendered is None:
                    continue
                tables.append(rendered)
                recreated[case_id] = op

        if not tables:
            continue
        camel = "".join(p.title() for p in module.split("_"))
        gocode = []
        gocode.append("// Copyright 2026 The go-python Authors.  All rights reserved.")
        gocode.append("// Use of this source code is governed by a BSD-style")
        gocode.append("// license that can be found in the LICENSE file.")
        gocode.append("")
        gocode.append("// Code generated by gpytest/gen/make_go_cases.py from the "
                      "CPython v3.15.2 test module " + module + ". DO NOT EDIT.")
        gocode.append("")
        gocode.append("package gpytest")
        gocode.append("")
        gocode.append('import "testing"')
        gocode.append("")
        gocode.append("// cases%s holds the recreated assertions of %s." % (
            camel, module))
        gocode.append("var cases%s = []Case{" % camel)
        gocode.extend(tables)
        gocode.append("}")
        gocode.append("")
        gocode.append("// TestRecreated%s runs the recreated assertions of %s." % (
            camel, module))
        gocode.append("func TestRecreated%s(t *testing.T) {" % camel)
        gocode.append("\tRunCases(t, cases%s)" % camel)
        gocode.append("}")
        gocode.append("")
        out_path = out_dir / ("cases_%s_test.go" % module)
        out_path.write_text("\n".join(gocode), encoding="utf-8")
        report.append((module, len(tables),
                       len({t.split("Case: ")[1].split(",")[0] for t in tables})))

    with open(data_dir / "recreated.json", "w", encoding="utf-8") as fh:
        json.dump(recreated, fh, indent=1, sort_keys=True)
        fh.write("\n")

    for module, tables, cases in report:
        print("%-28s assertions=%-5d cases=%d" % (module, tables, cases))
    print("total assertions: %d, cases: %d" % (
        sum(r[1] for r in report), sum(r[2] for r in report)))


if __name__ == "__main__":
    main()
