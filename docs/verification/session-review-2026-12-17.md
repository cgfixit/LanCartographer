# Review session changes · 2026-12-17

Native macOS 27.2.1 (26B131), Apple Silicon, Go 1.27.5 and Apple clang 21.0.0.
Source `fc1dbd2` and ad-hoc signed bundle executable SHA-256
`753710405184b09a071170cf92152769c55983805e666c5b34cc9d86a30bea9f`.

## Local checks

Passed from the repository root with the pinned Go toolchain on PATH.

```sh
bash build/build.sh && shasum -a 256 dist/LanCartographer.app/Contents/MacOS/LanCartographer && python3 build/macos-smoke.py dist
go test ./internal/gui ./internal/session -run '^(TestSessionFilteredEvidence|TestSessionReviewKinds|TestSessionCompareAddressMove|TestSessionCompareCertificate|TestSessionCompareCoverageAndObservations|TestSessionReportSelectionAndRedaction|TestSessionsSelectionPreviewAndSnapshotOwnership|TestPrepareRescanOnlyFillsInputs)$' -count=1
gofmt -l . && go vet ./... && GOTOOLCHAIN=$(go env GOVERSION) CGO_ENABLED=1 go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...
```

Both packaged entry points passed refusal, authorized loopback, HTTP title and JSON checks.
Computer Use drove the packaged app with disposable APPDATA and an owned
loopback fixture (`python3 -I .agents/skills/verify-lancartographer/scripts/fixture.py --dir "$tmp/fx"`).

Compared two synthetic saved sessions on the rescan branch and this candidate.
The candidate showed six changes across six categories. Selected a TCP state
change, switched to Services and shares and confirmed one hidden selection.
Device… showed all three changes at the address. Select visible added the
title change. The private text export contained exactly the two selected
rows with address and title aliases. Checked the file for the synthetic
identifiers and discovered text. A different context disabled export and
cleared the list. The fixture event count stayed at nine during review.
Checked dark and light themes. No synthetic address was scanned. In light mode the address move
showed the correct Before and After addresses for the matched MAC.
The app was built before committing the source changes, so Go reports
b04cd43 with local changes. The application source is recorded in fc1dbd2.

[Before](session-review/review-before.jpg) · [Summary](session-review/summary-dark.jpg) · [Categories](session-review/filter-dark.jpg) · [Hidden selection](session-review/hidden-dark.jpg) · [Device observations](session-review/device-dark.jpg) · [Light theme](session-review/summary-light.jpg) · [Address move](session-review/move-light.jpg)

No native Windows, Intel Mac, minimum-OS runtime or downloaded release acceptance.
Hosted CI is reported separately on the PR.
