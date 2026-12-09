# Fork tooling

This fork (`Florian-Audouard/kqmsim`) follows `KQM-git/kqmsim` `develop` daily and
adds objects upstream does not ship yet. The fork's own objects never live in
upstream's generated files in a form a merge has to resolve.

- `fork/objects/<key>.json`: one spec per custom object, generated from nanoka by
  `fork/scripts/fetch_spec.py` (stats, promotion data, names, passive text).
- `fork/scripts/splice.py`: idempotent. Strips what it added last time
  (`fork/spliced.json` lists it), drops every spec whose id upstream now ships,
  then adds the rest back:
  - `pkg/core/keys/weapon.dm.go`: lines before `InvalidWeapon`, tagged `fork:custom`
    (an iota enum cannot be extended from another file);
  - the UI JSON files: keys appended at the end of the object;
  - `pkg/catalog`, `pkg/shortcut`, `internal/services/assets`, `pkg/simulation`:
    `*.fork.go` files that fill upstream's maps from `init()`;
  - per object: `zz_<key>.dm.go` and the docs reference page.
- `fork/scripts/sync.sh` (run daily by `.github/workflows/fork-sync.yml`): strip,
  merge upstream, splice, build, test.

**Upstream wins.** When upstream ships an object with the same id, splice deletes
our spec and our package (keeping any file upstream has at the same path) and logs
it; the sync commit message lists what was dropped.

Custom packages have no `config.yml`: the pipeline would need the id in the live
datamine, which a beta object is not in. Only weapons are wired; artifacts need a
`KINDS` entry in `splice.py` and a spec generator.

To add an object, use the `add-object` skill (`.claude/skills/add-object/SKILL.md`).
