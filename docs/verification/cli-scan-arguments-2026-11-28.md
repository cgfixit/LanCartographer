# CLI scan arguments on macOS

Compared main `d305381` with the CLI parser change on macOS 27.2.1
(26B131, arm64), Go 1.27.4 and Apple clang 21.0.0. Both packages were
built with `bash build/build.sh`. Each run used a disposable `APPDATA`.

An HTTP server listening on `127.0.0.1:8080` counted accepted TCP
connections. With no file named `missing.json` in the working directory,
the baseline accepted this command, contacted the fixture three times,
printed a successful inventory and exited 0.

```sh
dist/lancartographer-cli --range 127.0.0.1/32 --ports 8080 --timeout 100ms \
  --i-am-authorized --json - extra --expect missing.json
```

The candidate rejected the same command with exit 2 and a diagnostic on
stderr. Stdout was empty and the connection count stayed unchanged.
Appending `--range=` or `-- extra` to the valid flags produced the same
exit, output separation and connection count. The packaged CLI and the
app executable with `--cli` agreed in all three cases. Removing the
invalid arguments returned the expected port and HTTP title.

`TestInvalidScanArgumentsStopBeforeDiscovery` used an injected interface
list to exercise bare targets and empty ranges without ever scanning a
physical network. All five cases reached interface discovery on main.
All five stopped before discovery on the candidate. The existing
omitted-range test still merged the two synthetic local subnets.

`python3 build/macos-smoke.py dist` passed for both entry points.
In the signed app, Computer Use exercised the first-run notice, declined
and then confirmed a loopback scan, selected the single host and switched
to the dark theme. The detail pane showed port 8080 and the fixture title
`Directory listing for /`. The app executable's SHA-256 was
`fc8105abc257352d0ddf6433d138456fbedb45455f35f2ca3d7e91886a6d7eeb`.
The CLI's was `4dfeac7c99cef0b94c1f9d31da3ba10deb6385dde735435e21ede0fe34a17991`.
Native Windows and Intel macOS were outside this local run.
