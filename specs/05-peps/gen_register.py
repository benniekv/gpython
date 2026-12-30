#!/usr/bin/env python3
"""Generate specs/05-peps/06-register.md from the peps.python.org JSON index.

Usage: python3 gen_register.py <peps.json> <out.md>
"""
import json
import sys

# group letter -> (heading, disposition)
GROUPS = {
    "L": ("Language, compiler and VM", "Adhere"),
    "I": ("Import system and modules", "Adhere"),
    "R": ("Runtime, builtins and stdlib", "Adhere"),
    "B": ("Building and testing standards", "Standard"),
    "N": ("Not applicable to gpython", "Not applicable"),
}

PEP_GROUP = {}


def assign(group, numbers):
    for n in numbers:
        if n in PEP_GROUP:
            raise SystemExit(f"PEP {n} assigned twice")
        PEP_GROUP[n] = group


assign("L", [
    263, 3120, 3131, 448, 465, 468, 479, 487, 492, 498, 515, 520, 525, 526,
    530, 563, 570, 572, 593, 614, 626, 634, 635, 636, 649, 654, 657, 661, 667,
    678, 686, 695, 696, 701, 709, 749, 750, 758, 765, 798, 800, 814,
])
assign("I", [
    302, 328, 338, 366, 420, 451, 489, 552, 562, 810, 829,
])
assign("R", [
    378, 428, 435, 441, 442, 461, 471, 484, 495, 506, 519, 524, 540, 553, 557,
    560, 564, 567, 574, 578, 584, 585, 594, 597, 604, 612, 613, 615, 616, 618,
    632, 646, 647, 655, 673, 675, 680, 681, 688, 692, 698, 702, 705, 728, 734,
    742, 747, 784, 799,
])
assign("B", [
    0, 1, 8, 257, 387, 399,
])
assign("N", [
    384, 503, 508, 509, 528, 529, 538, 569, 573, 577, 587, 590, 602, 617, 623,
    624, 642, 644, 652, 656, 659, 669, 670, 683, 684, 689, 693, 699, 703, 711,
    719, 723, 741, 743, 744, 745, 761, 768, 776, 779, 782, 788, 790, 793, 803,
    820, 826, 831,
])

# NA_REASON gives every not-applicable PEP the category that explains it; the
# categories are described in 07-not-applicable.md.
NA_REASON = {}
for _numbers, _reason in [
    ([384, 573, 587, 590, 623, 624, 644, 652, 670, 689, 699, 741, 768,
      782, 788, 793, 803, 820], "C API"),
    ([659, 669, 683, 684, 703, 744, 779, 831], "CPython internals"),
    ([509], "CPython internals"),
    ([569, 602, 693, 719, 745, 761, 790, 826], "release process"),
    ([503, 508, 656, 711, 723], "packaging"),
    ([528, 529, 538], "platform encoding"),
    ([776], "platform port"),
    ([577, 642, 743], "not accepted"),
    ([617], "parser generator"),
]:
    for _n in _numbers:
        NA_REASON[_n] = _reason

# Disposition overrides for statuses that are not normative.
DISPOSITION = {
    563: "Superseded (by PEP 649/749)",
    577: "Withdrawn",
    642: "Rejected",
    743: "Rejected",
    711: "Draft",
    744: "Draft",
    0: "Active index",
    1: "Active process",
    8: "Active process",
    257: "Active informational",
}


def clean(title):
    return title.replace("\\*", "*").replace("``", "`")


def main():
    src, out = sys.argv[1], sys.argv[2]
    peps = json.load(open(src))
    lines = []
    lines.append("# 06 - PEP register")
    lines.append("")
    lines.append("Every PEP gpython tracks, in PEP-number order, with the metadata the")
    lines.append("official index at `https://peps.python.org/api/peps.json` serves")
    lines.append("(retrieved 2026-12-30, 750 entries, sha256")
    lines.append("`03bdca75a84dd32300394b664c8de83d445f761fe4b346112b41c60dbeac16a4`).")
    lines.append("The title, status, type, version and URL columns are taken verbatim from that")
    lines.append("index; the group and disposition columns are this project's classification.")
    lines.append("")
    lines.append("Group keys: **L** language, compiler and VM; **I** import system and")
    lines.append("modules; **R** runtime, builtins and stdlib; **B** building and testing")
    lines.append("standards; **N** not applicable to gpython (see `07-not-applicable.md`).")
    lines.append("")
    lines.append("Disposition **Adhere** means the PEP changes observable behaviour of")
    lines.append("CPython 3.15 and gpython must match it, or record a deviation; **Standard**")
    lines.append("means it governs how the code and tests are written; **Not applicable**")
    lines.append("names the category that explains why the PEP does not oblige gpython")
    lines.append("(the categories and the per-PEP reasoning are in `07-not-applicable.md`).")
    lines.append("")
    lines.append("| PEP | Title | Status | Type | Version | Group | Disposition | URL |")
    lines.append("|---:|---|---|---|---|---|---|---|")
    missing = []
    for n in sorted(PEP_GROUP):
        d = peps.get(str(n))
        if d is None:
            missing.append(n)
            continue
        g = PEP_GROUP[n]
        disp = DISPOSITION.get(n, GROUPS[g][1])
        if g == "N":
            if n not in NA_REASON:
                raise SystemExit(f"PEP {n} is not applicable without a reason")
            disp = f"Not applicable ({NA_REASON[n]})"
        elif n in NA_REASON and g != "N":
            raise SystemExit(f"PEP {n} has a not-applicable reason but group {g}")
        if d["status"] == "Superseded" and n != 563:
            disp = "Superseded"
        version = d["python_version"] or "-"
        lines.append(
            f"| {n} | {clean(d['title'])} | {d['status']} | {d['type']} | "
            f"{version} | {g} | {disp} | {d['url']} |"
        )
    if missing:
        raise SystemExit(f"PEPs not in the index: {missing}")
    lines.append("")
    counts = {}
    for n in PEP_GROUP:
        g = PEP_GROUP[n]
        counts[g] = counts.get(g, 0) + 1
    lines.append(
        f"Tracked PEPs: {len(PEP_GROUP)} "
        + "(" + ", ".join(f"{g} {counts.get(g, 0)}" for g in sorted(GROUPS)) + ")."
    )
    lines.append("")
    lines.append("## Regenerating this table")
    lines.append("")
    lines.append("The table is generated, never hand-edited. The generator holds the")
    lines.append("group assignment; the metadata comes from the index:")
    lines.append("")
    lines.append("```sh")
    lines.append("curl -sS -o /tmp/peps.json https://peps.python.org/api/peps.json")
    lines.append("sha256sum /tmp/peps.json   # compare with the hash above")
    lines.append("python3 specs/05-peps/gen_register.py /tmp/peps.json specs/05-peps/06-register.md")
    lines.append("```")
    lines.append("")
    lines.append("When the index changes, re-run the generator and review the diff: a")
    lines.append("status change (for example a Draft PEP becoming Final, or a new PEP")
    lines.append("for the next target version) is a change to this spec set.")
    lines.append("")
    open(out, "w").write("\n".join(lines))
    print(f"wrote {out}: {len(PEP_GROUP)} PEPs, groups {counts}")


if __name__ == "__main__":
    main()
