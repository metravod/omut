---
status: done
updated: 2026-12-20
by: opencode/glm-5.4
---
# Release v0.11.3
**Goal:** ship `omut start --preview` (D28) and the end of the false `stale-brief` in a shallow clone as one patch.
**Where we got:** work commits d28817a and 8122b4d, release-prep 3a8d142, annotated v0.11.3 on it. Published release: https://github.com/metravod/omut/releases/tag/v0.11.3, with an upgrade note above the changelog: `fetch-depth: 0` for workflows copied from the recipe before this release.
**Verified:** final go vet ./... and go test ./... pass; strict check clean. Release workflow 50545548445 green (macOS tests, goreleaser); six archives and checksums.txt, the darwin/arm64 digest matches; cask 0.11.3 (tap commit 870149e); install.sh checksum-verified into a temporary prefix, the binary reports 0.11.3. This machine upgraded via brew to 0.11.3. Released-binary smoke: `start --preview` on this repository gives the hook's text (10 404 characters); an empty directory gets the message and exit 1 and stays empty; a depth-1 clone at a502a15 reports `shallow-history` and exits 0 under `--fail-on warn`, where 0.11.2 said `stale-brief` and exited 1. `omut zero` at the pack root and in every project: the tool files were already at this version's text; it created the missing CLAUDE.md link in kupu.
**Not verified:** the other five released binaries; the mise and busybox install paths on 0.11.3 (CI's install job covers them on the next push).
**Open:** none.
**Next step:** none.
