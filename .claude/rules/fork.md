# Fork: custom objects

This fork adds objects upstream does not ship yet. They live in `fork/` (specs, splice and sync scripts; see `fork/README.md`) and are spliced into the generated files by `python fork/scripts/splice.py`. To add one, use the `add-object` skill. Never hand-edit the spliced entries.

This lives here rather than in `CLAUDE.md` so the daily upstream merge never touches it: a `-X theirs` retry on a `CLAUDE.md` conflict would drop the section.
