# Technical Contract — Packaging and Releases

- Linux ships as `Logbook-<version>-x86_64.AppImage`; KDE Plasma is a primary Linux desktop target and portal integration should remain functional.
- Windows ships as `Logbook-<version>-amd64-installer.exe` via Wails NSIS.
- Pull requests build/smoke packaging artifacts on the relevant platform/distro lanes.
- PR Windows installers and AppImages expire after one day. The standalone Windows executable is omitted on PRs; version-tag releases keep their uploads and default retention. AppImage uploads remain mandatory for downstream distro smoke jobs.
- Superseded runs for the same PR are canceled. The trusted default-branch cleanup workflow handles artifacts for closed PRs without executing PR code; open-PR artifacts and release assets are preserved.
- Ordinary pushes/merges to `main` do not create user-facing releases.
- Stable/prerelease GitHub Releases are created from version tags whose version matches `wails.json`.
- Release artifacts include checksums according to the release workflow.
- Packaging scripts/build metadata are development/release infrastructure, not runtime dependencies users must install manually.
- Ordinary local builds use the committed Wails bindings and do not rewrite `frontend/wailsjs/` or synchronize `go.mod`; binding regeneration is an explicit step after exported Wails methods change.

## Artifact storage incident — 2026-10-25

The inspected PR heads for [#138 (`49f593c`)](https://github.com/julsales/Logbook/actions/runs/40219067518),
[#139 (`03b9160`)](https://github.com/julsales/Logbook/actions/runs/40219806724), and
[#140 (`95229e0`)](https://github.com/julsales/Logbook/actions/runs/40219819411) passed Go tests,
frontend checks, Windows/Linux path and SQLite checks, installer builds, and the
smoke checks performed in each packaging job. Both installer uploads failed with
`Failed to CreateArtifact: Artifact storage quota has been hit`. The six downstream
AppImage distro smoke checks were skipped because they require the uploaded
AppImage; they must not be reported as passing.

The AppImage upload is a required handoff between jobs, and Windows PR installers
remain available for manual testing under the existing one-day policy. #138 and
#139 already inherited one-day retention, omission of standalone Windows PR
executables and cancellation of superseded PR runs. #140's older RF01 base lacked
those workflow settings; this revision brings them forward without changing
build/smoke gates or release uploads. Cleanup on PR closure is handled by the
trusted default-branch workflow.
Keep build, file-existence and smoke failures blocking. Upload failure also stays
blocking; the workflow makes one upload attempt rather than retrying the same
quota failure immediately.

A repository artifact inventory on this date found four unexpired archives,
totalling **198,089,342 bytes**: AppImage, installer, and standalone executable from
[open PR #110's October 8 run](https://github.com/julsales/Logbook/actions/runs/37743266374),
plus an AppImage from a
[September 14 main run](https://github.com/julsales/Logbook/actions/runs/34886929961).
These predate the retention changes and still expire after 90 days. No artifact
was deleted. This repository inventory does not establish the account's billed
storage or remaining quota; the available credential cannot inspect the owner's
billing settings.

To unblock uploads, a repository/account administrator must inspect GitHub's
Actions storage and billing usage, then choose whether to authorize removal of
specific old artifacts, wait for expiry/recalculation, or adjust the account's
storage budget. Do not delete open-PR artifacts or release assets automatically.
The failed upload logs state that usage is recalculated every 6–12 hours, so an
immediate rerun is not evidence that storage has recovered. Once storage is
available, rerun CI and verify the upload plus all downstream distro checks before
claiming complete packaging validation.
