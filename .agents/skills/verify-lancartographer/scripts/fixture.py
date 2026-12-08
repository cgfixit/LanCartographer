#!/usr/bin/env python3
"""Owned loopback fixture for verify-lancartographer.

Binds 127.0.0.1 only and never contacts anything. It starts:

  http    plain HTTP, page title "LanCartographer fixture"
  tls     HTTPS with a self-signed certificate (untrusted by design)
  tls8443 with --tls8443 only: the same certificate on 127.0.0.1:8443 when
          that port is free (null if taken). The scan engine only tries
          HTTPS on 443 and 8443, so scan-side certificate checks need it.
          8443 is shared by every run in the machine, and every scan's
          liveness sweep dials it, so it is opt-in: a run that holds it
          also logs other runs' sweeps.
  slow    accepts TCP and never answers (HTTP timeouts, Stop)
  full    listens with a full accept queue and never accepts, so a new
          connect gets no answer: the port state "timeout". Not logged.
  closed  a port reserved and released, so a connect is refused

Every accepted TCP connection and HTTP request is appended to
<dir>/fixture.log as one JSON line, so a run can prove whether the app
touched the fixture. Ports go to <dir>/fixture.json once all listeners are
up; that file appearing is the readiness signal.

Run with python3 -I. Stop it with SIGTERM to the PID that lcv recorded.
"""

import argparse
import http.server
import json
import os
import signal
import socket
import ssl
import subprocess
import sys
import threading
import time

TITLE = "LanCartographer fixture"
BODY = (
    "<!doctype html><html><head><title>" + TITLE + "</title></head>"
    "<body><p>Owned loopback fixture.</p></body></html>"
).encode()

_log_lock = threading.Lock()
_log_path = None


def log(event, **fields):
    rec = {"t": round(time.time(), 3), "event": event}
    rec.update(fields)
    with _log_lock, open(_log_path, "a", encoding="utf-8") as f:
        f.write(json.dumps(rec, sort_keys=True) + "\n")


class Handler(http.server.BaseHTTPRequestHandler):
    server_version = "lcv-fixture"
    sys_version = ""

    def do_GET(self):
        log("request", listener=self.server.name, method="GET", path=self.path,
            peer=self.client_address[0])
        self.send_response(200)
        self.send_header("Content-Type", "text/html; charset=utf-8")
        self.send_header("Content-Length", str(len(BODY)))
        self.end_headers()
        self.wfile.write(BODY)

    def do_HEAD(self):
        log("request", listener=self.server.name, method="HEAD", path=self.path,
            peer=self.client_address[0])
        self.send_response(200)
        self.send_header("Content-Type", "text/html; charset=utf-8")
        self.send_header("Content-Length", str(len(BODY)))
        self.end_headers()

    def log_message(self, *args):
        pass


class LoggingServer(http.server.ThreadingHTTPServer):
    daemon_threads = True

    def __init__(self, name, tls_ctx=None, port=0):
        self.name = name
        self.tls_ctx = tls_ctx
        super().__init__(("127.0.0.1", port), Handler)

    def get_request(self):
        sock, addr = self.socket.accept()
        log("connect", listener=self.name, peer=addr[0])
        if self.tls_ctx is not None:
            # Handshake in the handler thread, so a plain TCP probe
            # cannot stall the accept loop.
            sock = self.tls_ctx.wrap_socket(sock, server_side=True,
                                            do_handshake_on_connect=False)
        return sock, addr

    def handle_error(self, request, client_address):
        log("error", listener=self.name, peer=client_address[0],
            detail=str(sys.exc_info()[1])[:200])


def silent_listener(name):
    srv = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
    srv.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
    srv.bind(("127.0.0.1", 0))
    srv.listen(64)
    held = []

    def loop():
        while True:
            conn, addr = srv.accept()
            log("connect", listener=name, peer=addr[0])
            held.append(conn)  # never answer; closed at exit

    threading.Thread(target=loop, daemon=True).start()
    return srv.getsockname()[1]


def full_listener():
    """A listener whose accept queue is already full.

    listen(0) leaves room for about one pending connection; the fixture
    fills it with its own connects and never accepts. The kernel then drops
    new SYNs, so a client's connect times out instead of being refused.
    """
    srv = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
    srv.bind(("127.0.0.1", 0))
    srv.listen(0)
    port = srv.getsockname()[1]
    fillers = []
    for _ in range(4):
        c = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
        c.setblocking(False)
        try:
            c.connect(("127.0.0.1", port))
        except (BlockingIOError, OSError):
            pass
        fillers.append(c)
    time.sleep(0.2)
    return port, (srv, fillers)  # keep references alive


def released_port():
    s = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
    s.bind(("127.0.0.1", 0))
    port = s.getsockname()[1]
    s.close()
    return port


def self_signed(dirpath):
    cert = os.path.join(dirpath, "fixture-cert.pem")
    key = os.path.join(dirpath, "fixture-key.pem")
    subprocess.run(
        ["openssl", "req", "-x509", "-newkey", "rsa:2048", "-nodes",
         "-keyout", key, "-out", cert, "-days", "7",
         "-subj", "/CN=localhost",
         "-addext", "subjectAltName=DNS:localhost,IP:127.0.0.1"],
        check=True, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    ctx = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
    ctx.load_cert_chain(cert, key)
    return ctx


def main():
    global _log_path
    ap = argparse.ArgumentParser()
    ap.add_argument("--dir", required=True, help="run-private fixture directory")
    ap.add_argument("--tls8443", action="store_true",
                    help="also serve TLS on 127.0.0.1:8443 (shared port; opt-in)")
    args = ap.parse_args()
    os.makedirs(args.dir, exist_ok=True)
    _log_path = os.path.join(args.dir, "fixture.log")
    open(_log_path, "a").close()

    ctx = self_signed(args.dir)
    http_srv = LoggingServer("http")
    tls_srv = LoggingServer("tls", ctx)
    servers = [http_srv, tls_srv]
    tls8443 = None
    if args.tls8443:
        try:
            tls8443 = LoggingServer("tls8443", ctx, 8443)
            servers.append(tls8443)
        except OSError:
            tls8443 = None
    for srv in servers:
        threading.Thread(target=srv.serve_forever, daemon=True).start()
    slow = silent_listener("slow")
    full, _keep = full_listener()
    closed = released_port()

    state = {
        "pid": os.getpid(),
        "http": http_srv.server_address[1],
        "tls": tls_srv.server_address[1],
        "tls8443": tls8443.server_address[1] if tls8443 else None,
        "slow": slow,
        "full": full,
        "closed": closed,
        "title": TITLE,
        "log": _log_path,
    }
    tmp = os.path.join(args.dir, "fixture.json.tmp")
    with open(tmp, "w", encoding="utf-8") as f:
        json.dump(state, f)
    os.replace(tmp, os.path.join(args.dir, "fixture.json"))
    log("ready", **{k: state[k] for k in ("http", "tls", "tls8443", "slow", "full", "closed")})

    stop = threading.Event()
    signal.signal(signal.SIGTERM, lambda *_: stop.set())
    signal.signal(signal.SIGINT, lambda *_: stop.set())
    stop.wait()
    log("stopped")


if __name__ == "__main__":
    main()
