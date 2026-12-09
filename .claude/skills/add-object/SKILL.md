---
name: add-object
description: Add a weapon upstream KQM Sim does not ship yet (live or beta) to this fork, from its name in any language. Use when asked to add, implement or support a new weapon in the fork.
---

# Add a custom object to the fork

The fork keeps its own objects apart from upstream's generated files (see
`fork/README.md`). Never hand-edit a `*.dm.go`, `*.fork.go` or `*.dm.json` file and never
run the pipeline to regenerate them for a custom object: write the spec and the
passive, then splice.

## 1. Start from an up-to-date develop

```bash
git fetch origin develop && git switch -c object/<name> origin/develop
git fetch upstream develop   # splice needs upstream/develop to apply "upstream wins"
```

## 2. Find the id

```bash
python fork/scripts/fetch_spec.py find "Lumière argentée"
```

Searches nanoka (en, zh, ja, ko) and Amber (fr, de, es, ru, pt, it, tr, vi, th, id, zh-tw).
Each hit prints the id, the English name and the name that matched.

- **Beta**: the line is tagged `[beta]` when the id is in nanoka's
  `manifest.json` under `gi.new.<kind>`. A beta object also has no Amber page and no
  German/Spanish/Russian name yet; its numbers can still change before release.
- **Upstream wins**: if the id is already in `pkg/catalog/weapon.dm.go` (or in
  `upstream/develop`'s copy), stop: upstream ships it. If upstream ships it later,
  the daily sync deletes the fork's copy on its own.

## 3. Generate the spec

```bash
python fork/scripts/fetch_spec.py weapon <id> [--shortcut alias ...]
```

Writes `fork/objects/<key>.json`. Read `passive.desc` and `passive.params` (one list
per refinement): they are what the Go code has to implement.

## 4. Write the passive

`internal/weapons/<sword|claymore|spear|catalyst|bow>/<key>/<key>.go`, package `<key>`,
exporting `NewWeapon(c *core.Core, char *character.CharWrapper, p info.WeaponProfile) (info.Weapon, error)`
and a `Weapon` type with `SetIndex` and `Init`. Copy the closest existing weapon
rather than starting blank, and follow its conventions:

- refinement values as `base + step*float64(p.Refine)` matching `passive.params`;
- mod and status keys prefixed `<key>-`, event subscriptions keyed
  `fmt.Sprintf("<key>-%v", char.Base.Key.String())`;
- `modifier.NewBaseWithHitlag` / `AddStatus(..., true)` for timed buffs on the holder;
- party-wide buffs that depend on the active character go in `Init()` over
  `c.Player.Chars()` (see `catalyst/nightweavers`);
- independent stacks are separate status keys (see `common/blackcliff.go`);
- log weapon-specific procs with `glog.LogWeaponEvent`.

No `config.yml` in the package: the splice writes `zz_<key>.dm.go` itself.

## 5. Splice, build, test

```bash
python fork/scripts/splice.py
go build ./...
go test ./internal/... ./pkg/gcs/... ./pkg/reactable/...
GOOS=js GOARCH=wasm go build -o /dev/null ./cmd/wasm
python fork/scripts/splice.py --check     # must print "nothing to change"
```

## 6. Run a small sim

Write a config with the weapon on a character who triggers the passive
(`<char> add weapon="<key>" refine=1 lvl=90/90;`), then:

```bash
go run ./cmd/gcsim -c config.txt -sample sample.json -nb
```

Check the sample's `logs`: the weapon's mods are added (`stat mod added`, keys
`<key>-...`) and the stat they raise moves in the `final_stats` of later snapshots.

## 7. Open the PR on the fork, then merge it yourself

Commit with this repo's style (`feat(weapon): add <name>` plus bullets), push, then

```bash
gh pr create --repo Florian-Audouard/kqmsim --base develop
```

Say in the body whether the object is beta and which parts of the passive text were
interpreted.

Then merge it yourself, once `go build ./...`, the tests and `splice.py --check` pass —
nobody reviews this fork (see `.claude/rules/fork.md`):

```bash
gh pr merge --repo Florian-Audouard/kqmsim --squash --delete-branch
```

The site picks the object up at its next deploy. Report to the session that asked
for it the gcsim key and the interpretation calls.
