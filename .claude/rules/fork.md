# Fork: custom objects

This fork adds objects upstream does not ship yet. They live in `fork/` (specs, splice and sync scripts; see `fork/README.md`) and are spliced into the generated files by `python fork/scripts/splice.py`. To add one, use the `add-object` skill. Never hand-edit the spliced entries.

This lives here rather than in `CLAUDE.md` so the daily upstream merge never touches it: a `-X theirs` retry on a `CLAUDE.md` conflict would drop the section.

## Who runs this fork

Claude runs this fork end to end; the owner does not review it. Work on a branch, open a PR against `develop`, and **merge it yourself** (`gh pr merge --squash --delete-branch`) as soon as `go build ./...`, the tests and `python fork/scripts/splice.py --check` pass. No waiting for approval, no PR left open. Requests usually arrive from a genshin-manager session that started this one: report back there with what landed (gcsim key, interpretation calls, anything not verified).

When `fork-sync` fails (red run in Actions), fixing it is the same job: find why, fix on a branch, PR, merge.
