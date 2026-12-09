#!/usr/bin/env python3
"""Write fork/objects/<key>.json for a weapon, from live game data.

nanoka (static.nanoka.cc) is the main source: it serves the current beta build as
well as live, so an object upstream does not ship yet is still there. It only
carries English, Chinese, Japanese and Korean, so German, Spanish and Russian names
come from Amber (gi.yatta.moe), which only knows live objects; a beta object gets
"" for those three, the same thing upstream's pipeline writes for a missing name.

Usage:
  python fork/scripts/fetch_spec.py find "Lumière argentée"
  python fork/scripts/fetch_spec.py weapon 11438 [--shortcut alias ...] [--package dir]
"""

from __future__ import annotations

import argparse
import json
import re
import sys
import unicodedata
import urllib.error
import urllib.request
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
OBJECTS = ROOT / "fork" / "objects"

NANOKA = "https://static.nanoka.cc"
AMBER = "https://gi.yatta.moe/api/v2"

# gcsim's localisation file keys -> (source, language code). Order follows
# upstream's names.dm.json.
LANGUAGES = {
    "Chinese": ("nanoka", "zh"),
    "English": ("nanoka", "en"),
    "German": ("amber", "de"),
    "Japanese": ("nanoka", "ja"),
    "Korean": ("nanoka", "ko"),
    "Russian": ("amber", "ru"),
    "Spanish": ("amber", "es"),
}

# Amber languages searched by `find`, on top of nanoka's four.
AMBER_SEARCH = ["fr", "de", "es", "ru", "pt", "it", "tr", "vi", "th", "id", "cht"]

WEAPON_DIRS = {
    "WEAPON_SWORD_ONE_HAND": "sword",
    "WEAPON_CLAYMORE": "claymore",
    "WEAPON_POLE": "spear",
    "WEAPON_CATALYST": "catalyst",
    "WEAPON_BOW": "bow",
}

# Ascension caps are a property of the ascension phase, not of a weapon: phase n
# unlocks the same level for every weapon, so a patch cannot move them.
PROMO_LEVELS = [20, 40, 50, 60, 70, 80, 90]


def get_json(url: str):
    req = urllib.request.Request(url, headers={"User-Agent": "kqmsim-fork-tooling"})
    try:
        with urllib.request.urlopen(req, timeout=60) as r:
            return json.load(r)
    except urllib.error.HTTPError as e:
        if e.code == 404:
            return None
        raise


def nanoka_manifest():
    return get_json(f"{NANOKA}/manifest.json")["gi"]


def slug(name: str) -> str:
    # excel-hk4e's Slug: drop everything but [a-zA-Z0-9 ], capitalise each word.
    s = re.sub(r"[^a-zA-Z0-9 ]", "", name)
    return "".join(w[:1].upper() + w[1:] for w in s.split(" ") if w)


def clean_desc(s: str) -> str:
    s = re.sub(r"<[^>]*>", "", s)
    s = re.sub(r"\{LINK#[^}]*\}|\{/LINK\}", "", s)
    return s.replace("\\n", "\n")


def fold(s: str) -> str:
    s = unicodedata.normalize("NFKD", s).casefold()
    return "".join(c for c in s if not unicodedata.combining(c))


def cmd_find(args) -> int:
    gi = nanoka_manifest()
    want = fold(args.name)
    hits = {}
    index = get_json(f"{NANOKA}/gi/{gi['latest']}/{args.kind}.json") or {}
    for oid, rec in index.items():
        for lang in ("en", "zh", "ja", "ko"):
            if want in fold(rec.get(lang) or ""):
                hits[int(oid)] = (rec.get("en"), lang, rec.get(lang))
    for lang in AMBER_SEARCH:
        amber_kind = {"weapon": "weapon", "artifact": "reliquary"}[args.kind]
        data = get_json(f"{AMBER}/{lang}/{amber_kind}")
        items = ((data or {}).get("data") or {}).get("items") or {}
        for oid, rec in items.items():
            if want in fold(rec.get("name") or ""):
                hits.setdefault(int(oid), (None, lang, rec.get("name")))
    beta = set(gi.get("new", {}).get(args.kind, []))
    for oid, (en, lang, name) in sorted(hits.items()):
        if en is None:
            en = (index.get(str(oid)) or {}).get("en")
        tag = " [beta]" if oid in beta else ""
        print(f"{oid}\t{en}\t({lang}: {name}){tag}")
    if not hits:
        print("no match", file=sys.stderr)
        return 1
    return 0


def amber_name(lang: str, kind: str, oid: int) -> str:
    data = get_json(f"{AMBER}/{lang}/{kind}/{oid}")
    if not data or not isinstance(data.get("data"), dict):
        return ""
    return data["data"].get("name") or ""


def cmd_weapon(args) -> int:
    gi = nanoka_manifest()
    version = gi["latest"]
    oid = args.id
    en = get_json(f"{NANOKA}/gi/{version}/en/weapon/{oid}.json")
    if en is None:
        print(f"weapon {oid} not found on nanoka {version}", file=sys.stderr)
        return 1
    name = en["name"]
    key = slug(name).lower()
    beta = oid in set(gi.get("new", {}).get("weapon", []))

    names = {}
    for label, (src, lang) in LANGUAGES.items():
        if src == "nanoka":
            rec = en if lang == "en" else get_json(f"{NANOKA}/gi/{version}/{lang}/weapon/{oid}.json")
            names[label] = (rec or {}).get("name") or ""
        else:
            names[label] = amber_name(lang, "weapon", oid)

    base_props = [
        {"prop_type": p["prop_type"], "initial_value": p["init_value"], "curve": p["type"]}
        for p in en["weapon_prop"]
        if p.get("init_value") and p.get("prop_type") not in (None, "FIGHT_PROP_NONE")
    ]
    asc = en.get("ascension") or {}
    promo = [{"max_level": PROMO_LEVELS[0], "add_props": []}]
    for phase in sorted(asc, key=int):
        promo.append({
            "max_level": PROMO_LEVELS[int(phase)],
            "add_props": [{"prop_type": k.upper(), "value": v} for k, v in asc[phase].items()],
        })

    refinements = en.get("refinement") or {}
    r1 = refinements.get("1") or {}
    passive = {
        "name": r1.get("name", ""),
        "desc": clean_desc(r1.get("desc", "")),
        "params": [refinements[r]["param_list"] for r in sorted(refinements, key=int)],
    }

    spec = {
        "kind": "weapon",
        "id": oid,
        "key": key,
        "ident": slug(name),
        "name": name,
        "rarity": en["rarity"],
        "class": en["weapon_type"],
        # The pipeline uses AwakenIcon, which is the base icon plus "_Awaken".
        "image_name": en["icon"] + "_Awaken",
        "package": args.package or f"internal/weapons/{WEAPON_DIRS[en['weapon_type']]}/{key}",
        "shortcuts": args.shortcut or [],
        "base_props": base_props,
        "promo_data": promo,
        "names": names,
        "passive": passive,
        "source": {"nanoka": version, "beta": beta},
    }
    if args.package is None:
        existing = OBJECTS / f"{key}.json"
        if existing.exists():
            old = json.loads(existing.read_text(encoding="utf-8"))
            spec["package"] = old.get("package", spec["package"])
            if not args.shortcut:
                spec["shortcuts"] = old.get("shortcuts", [])

    OBJECTS.mkdir(parents=True, exist_ok=True)
    out = OBJECTS / f"{key}.json"
    out.write_text(json.dumps(spec, ensure_ascii=False, indent=2) + "\n", encoding="utf-8", newline="\n")
    print(f"wrote {out.relative_to(ROOT).as_posix()} (key={key}, ident={spec['ident']}, beta={beta})")
    return 0


def main() -> int:
    if hasattr(sys.stdout, "reconfigure"):
        sys.stdout.reconfigure(encoding="utf-8")
    ap = argparse.ArgumentParser()
    sub = ap.add_subparsers(dest="cmd", required=True)
    f = sub.add_parser("find", help="look an object up by name, in any language")
    f.add_argument("name")
    f.add_argument("--kind", default="weapon", choices=["weapon", "artifact"])
    w = sub.add_parser("weapon", help="write the spec for one weapon id")
    w.add_argument("id", type=int)
    w.add_argument("--shortcut", action="append", help="extra config alias (repeatable)")
    w.add_argument("--package", help="Go package dir (default internal/weapons/<class>/<key>)")
    args = ap.parse_args()
    return {"find": cmd_find, "weapon": cmd_weapon}[args.cmd](args)


if __name__ == "__main__":
    sys.exit(main())
