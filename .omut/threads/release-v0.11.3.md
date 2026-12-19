---
status: active
updated: 2026-12-20
by: opencode/glm-5.4
---
# Release v0.11.3
**Goal:** ship `omut start --preview` (D28) and the end of the false `stale-brief` in a shallow clone as one patch.
**Where we got:** work commits d28817a and 8122b4d are on main, CI and the meta check green on both. The release-prep meta commit carries the annotated v0.11.3.
**Verified:** final go vet ./... and go test ./... pass; strict check clean; CI 50545414412 and the meta workflow 50545414403, now with the whole history, are green on 8122b4d.
**Not verified:** the release workflow, the assets, the cask and the released binary: below, once run.
**Open:** none.
**Next step:** tag v0.11.3 and push it; verify the workflow, the six archives and checksums, the cask; then brew upgrade and zero across the pack.
