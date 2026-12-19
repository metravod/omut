---
status: done
updated: 2026-12-20
by: opencode/glm-5.4
---
# stale-brief in a shallow clone
**Goal:** no false `stale-brief` from a shallow clone, the default checkout of the documented CI recipe; where the history can't date the change, `check` says so (D22: unknown Git state stays explicit).
**Where we got:** found 2026-12-20, when a meta-only commit turned this repository's badge red: in a depth-1 clone the oldest commit stands for all the history before it, and git shows it as creating every file. Now `lastCommit` leaves the commits listed in the shallow file out of the log; when nothing else touched the project, the change is unknown: no warning, and an info finding `shallow-history` (spec §8, the help table). Uncommitted changes still count. The recipe in docs/hooks.md and this repository's omut.yml fetch the whole history (`fetch-depth: 0`), which dates the change exactly. Released in v0.11.3 with `start --preview` → start-preview.md.
**Verified:** go vet ./... and go test ./... pass. TestStaleBriefInAShallowClone: a complete clone and a depth-3 clone date the change; depth 1 and 2 give `shallow-history` and no `stale-brief`; an uncommitted edit in a depth-1 clone is `stale-brief`. Red without the change. The built binary on a depth-1 clone of this repository at a502a15: 0.11.2 says `stale-brief ... changed on 2026-12-20 ... updated 2026-11-12` and exits 1 under `--fail-on warn`; the fix says `shallow-history` and exits 0; with the history fetched, "All good."
**Not verified:** a shallow clone that is also a linked worktree; a cut that is the true root, where the clone would still say `shallow-history`; CI with `fetch-depth: 0` elsewhere than this repository.
**Open:** a trade-off, taken deliberately: in a shallow clone `check` no longer sees a really stale brief when the change is its oldest commit; the info finding and the recipe point at the history. A warning instead would turn the badge red for every workflow copied from the recipe before 0.11.3.
**Next step:** none; released in v0.11.3 (8122b4d) → release-v0.11.3.md.
