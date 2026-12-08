# Saving favorites on macOS, 2026-12-08

Verified on Apple Silicon, macOS 27.2.1 (26B131), Go 1.27.4, Apple clang
21.0.0, and Fyne 2.8.4. The baseline was `ae26c3a`. The candidate was
the favorites-save patch applied to that revision.

| Binary | SHA-256 |
| --- | --- |
| Baseline bundle executable | `6e2e02786f8b0dc68df03227f133ab6d412d522a966bf45fee828eb497c14775` |
| Candidate bundle executable | `6cebc236ca9d333b8a671c587af5eda2357371c37189237ebb958e6dc2bb6778` |
| Candidate CLI | `e71a242078762919c35c6ad6d77e203fde8c007fd783562889df917db200027a` |

## Native app

Launched the bundle executable with a disposable `APPDATA`, then used
Computer Use to drive the File menu.

| Action | Observed result |
| --- | --- |
| Save from an empty baseline inventory | The seeded favorites file became `[]`. No prompt or save message appeared. |
| Save from an empty candidate inventory | The status bar showed `Nothing to save: the inventory is empty` in both themes. The two seeded favorites kept the same checksum. |
| Scan `127.0.0.1/32` on the owned HTTP port and one closed port | The confirmation named the loopback target. After approval, the inventory showed one host and one open port. |
| Save with two favorites already on disk | The prompt showed `Replace 2 saved favorites with 1 host?` in both themes. Choosing **No** kept the checksum. |
| Choose **Yes** | The status bar showed `Saved 1 favorite`. The JSON had one loopback host, the open port and its fixture title, and the closed port. The file mode was 600. |
| Save after moving the fixture file aside | The first save completed without a prompt and reproduced the confirmed JSON byte for byte. |
| Load the saved inventory | The loopback row returned and the details panel cleared its selection. The fixture received no extra requests during save or load. |

Crops show the messages and keep local machine names out of the record.

![Baseline empty save status bar](favorites-save/baseline-empty-light.png)
![Candidate empty save status bar](favorites-save/candidate-empty-dark.png)
![Replacement confirmation in dark theme](favorites-save/replace-dark.png)
![Replacement confirmation in light theme](favorites-save/replace-light.png)
![Successful favorites save status bar](favorites-save/saved-light.png)

## Packaged and focused checks

```sh
bash build/build.sh
python3 build/macos-smoke.py dist
gofmt -l .
go vet ./...
go test -race ./internal/favorites -run 'Test(Save|Load|ConcurrentFirstSave)' -count=1
go test ./internal/appdata -run '^Test(FileWritesUseWriteFile|WriteFile)' -count=1
go test ./internal/gui -run 'Test(TableNameSortKeepsFavoritesInIPOrder|LoadFavorites|SessionCaptureCompletionCancellationAndFavorites)' -count=1
go test ./internal/gui -run '^TestAppDataSaveCleanup/favorites.json$' -count=1
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build ./internal/appdata ./internal/favorites
```

The package build, smoke, focused Go checks, and Windows cross-compile
passed. Both packaged macOS entry points refused loopback without
authorization and returned matching JSON through stdout and file export
after authorization. The concurrent first-save test allowed one writer to
publish and left one complete file.

Native Windows and Intel Mac acceptance were outside this run. Hosted CI
covers the Windows and macOS build and test matrix. Exclusive first creation
uses a hard link in the app data directory and reports the filesystem error
if the destination filesystem cannot create it.
