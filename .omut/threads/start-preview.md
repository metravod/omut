---
status: done
updated: 2026-12-20
by: opencode/glm-5.4
---
# start --preview: the human's view of a session's context
**Goal:** `omut start --preview` prints what a session would get, so a person reads what the agent reads without knowing about `hook` (D28 → ../decisions.md).
**Where we got:** released in v0.11.3 (d28817a) → release-v0.11.3.md. `start --preview` prints the text of `hook start --preview` and writes nothing; where there is no meta it says so and exits 1, and so does `hook start --preview`, while the hook itself stays silent. In a pack a project is named as for `start`; the root, or `..` from a project, gives the lead's overview. Help, spec §7, README and the flags test are updated. Origin: the human typed `omut start --preview` on 2026-11-11 and met an unknown flag.
**Verified:** go vet ./... and go test ./... pass. TestStartPreview is red without the change and green with it: the hook's text from any depth, the pack root and `..`, a missing project refused, nothing written with or without meta, the hook still silent. The built binary on this repository gives 8 400 characters, the same as the hook; on an empty directory it says so, exits 1 and leaves it empty.
**Not verified:** a linked worktree and private meta through `start --preview` in a live session (the preview delegates to `hook start`, which has its own tests); whether a person finds the flag from the overview alone.
**Open:** none.
**Next step:** none; released in v0.11.3.
