#!/usr/bin/env python3
"""Valida que el arnes de paridad sea deterministico sin necesitar el API Java.

Levanta un servidor HTTP local con respuestas fijas (que incluyen ids y marcas
de tiempo), captura dos veces en directorios distintos y compara los archivos.
"""
from __future__ import annotations

import filecmp
import json
import os
import subprocess
import sys
import threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

HERE = Path(__file__).resolve().parent
CAPTURE = HERE / "capture.py"


class Handler(BaseHTTPRequestHandler):
    def do_GET(self) -> None:  # noqa: N802
        payload = json.dumps(
            {
                "diveDayId": 512,
                "timestamp": "2024-06-15T10:30:45.123Z",
                "nested": {"id": 999, "value": 1.2345678901},
            },
            sort_keys=True,
        ).encode("utf-8")
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(payload)))
        self.end_headers()
        self.wfile.write(payload)

    def log_message(self, format: str, *args: object) -> None:
        return


def main() -> int:
    server = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
    thread = threading.Thread(target=server.serve_forever, daemon=True)
    thread.start()
    base_url = f"http://127.0.0.1:{server.server_address[1]}"

    first = HERE / "_selftest_first"
    second = HERE / "_selftest_second"
    env = os.environ.copy()
    env.setdefault("PARITY_USER_TOKEN", "selftest-user")
    env.setdefault("PARITY_ADMIN_TOKEN", "selftest-admin")
    code = 0
    try:
        for target in (first, second):
            if target.exists():
                for child in target.glob("*.json"):
                    child.unlink()
            result = subprocess.run(
                [sys.executable, str(CAPTURE), "capture", "--base-url", base_url,
                 "--expected", str(target), "--only", "health"],
                cwd=HERE.parent, text=True, capture_output=True, env=env,
            )
            if result.returncode != 0:
                print(result.stdout)
                print(result.stderr, file=sys.stderr)
                return result.returncode

        left = sorted(p.name for p in first.glob("*.json"))
        right = sorted(p.name for p in second.glob("*.json"))
        if left != right:
            print(f"ERROR: conjuntos de instantaneas distintos: {left} != {right}")
            return 1
        for name in left:
            if not filecmp.cmp(first / name, second / name, shallow=False):
                print(f"ERROR: instantanea no determinista: {name}")
                return 1
        print(f"OK: {len(left)} instantaneas identicas en dos capturas consecutivas")
        return code
    finally:
        server.shutdown()
        server.server_close()
        for target in (first, second):
            if target.exists():
                for child in target.glob("*.json"):
                    child.unlink()
                target.rmdir()


if __name__ == "__main__":
    sys.exit(main())
