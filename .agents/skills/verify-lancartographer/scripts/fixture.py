#!/usr/bin/env python3
"""Owned loopback fixture for verify-lancartographer.

Binds 127.0.0.1 only and never contacts anything. It starts:

  http    plain HTTP, page title "LanCartographer fixture"
  tls     HTTPS with a self-signed certificate (untrusted by design)
  tls8443 the same certificate on 127.0.0.1:8443 when that port is free.
          The scan engine only tries HTTPS on 443 and 8443, so certificate
          expiry and trust in scan results need this one. Null if taken.
  slow    accepts TCP and never answers (timeouts and Stop)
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
    args = ap.parse_args()
    os.makedirs(args.dir, exist_ok=True)
    _log_path = os.path.join(args.dir, "fixture.log")
    open(_log_path, "a").close()

    ctx = self_signed(args.dir)
    http_srv = LoggingServer("http")
    tls_srv = LoggingServer("tls", ctx)
    servers = [http_srv, tls_srv]
    try:
        tls8443 = LoggingServer("tls8443", ctx, 8443)
        servers.append(tls8443)
    except OSError:
        tls8443 = None
    for srv in servers:
        threading.Thread(target=srv.serve_forever, daemon=True).start()
    slow = silent_listener("slow")
    closed = released_port()

    state = {
        "pid": os.getpid(),
        "http": http_srv.server_address[1],
        "tls": tls_srv.server_address[1],
        "tls8443": tls8443.server_address[1] if tls8443 else None,
        "slow": slow,
        "closed": closed,
        "title": TITLE,
        "log": _log_path,
    }
    tmp = os.path.join(args.dir, "fixture.json.tmp")
    with open(tmp, "w", encoding="utf-8") as f:
        json.dump(state, f)
    os.replace(tmp, os.path.join(args.dir, "fixture.json"))
    log("ready", **{k: state[k] for k in ("http", "tls", "tls8443", "slow", "closed")})

    stop = threading.Event()
    signal.signal(signal.SIGTERM, lambda *_: stop.set())
    signal.signal(signal.SIGINT, lambda *_: stop.set())
    stop.wait()
    log("stopped")


if __name__ == "__main__":
    main()
