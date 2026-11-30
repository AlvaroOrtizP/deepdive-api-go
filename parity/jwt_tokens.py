#!/usr/bin/env python3
"""Genera tokens JWT de prueba para el arnes de paridad.

Los tokens se crean en memoria y se pasan como variables de entorno al proceso
de captura; nunca se imprimen ni se escriben en disco. La clave se lee del
valor por defecto de application.yml (o de JWT_SECRET si se exporta), sin
mostrarla.

Uso:
  python parity/jwt_tokens.py capture [--base-url URL] [--expected DIR]
  python parity/jwt_tokens.py check   [--base-url URL] [--expected DIR]
"""
from __future__ import annotations

import base64
import hashlib
import hmac
import json
import os
import re
import subprocess
import sys
import time
from pathlib import Path
from typing import Callable

ROOT = Path(__file__).resolve().parent.parent
JAVA_CONFIG = (
    ROOT.parent
    / "deepdive-api"
    / "boot"
    / "src"
    / "main"
    / "resources"
    / "application.yml"
)
EXPIRATION_SECONDS = 24 * 60 * 60


def jwt_secret() -> str:
    configured = os.environ.get("JWT_SECRET")
    if configured:
        return configured
    text = JAVA_CONFIG.read_text(encoding="utf-8")
    match = re.search(r"^\s*secret:\s*\$\{JWT_SECRET:([^}]+)\}\s*$", text, re.MULTILINE)
    if not match:
        raise RuntimeError("no se pudo leer el secreto JWT por defecto de application.yml")
    return match.group(1).strip().strip("'\"")


def signing_algorithm(secret: str) -> tuple[str, Callable[..., object]]:
    """JJWT elige el HMAC mas fuerte que permite el tamano de la clave."""
    size = len(secret.encode("utf-8"))
    if size >= 64:
        return "HS512", hashlib.sha512
    if size >= 48:
        return "HS384", hashlib.sha384
    if size >= 32:
        return "HS256", hashlib.sha256
    raise RuntimeError("la clave JWT es demasiado corta para JJWT (minimo 256 bits)")


def b64url(data: bytes) -> str:
    return base64.urlsafe_b64encode(data).rstrip(b"=").decode("ascii")


def make_token(subject: str, roles: list[str], secret: str) -> str:
    algorithm, digest = signing_algorithm(secret)
    now = int(time.time())

    def encode(part: dict[str, object]) -> str:
        raw = json.dumps(part, separators=(",", ":"), sort_keys=True).encode("utf-8")
        return b64url(raw)

    signing_input = f"{encode({'alg': algorithm})}.{encode({'sub': subject, 'roles': roles, 'iat': now, 'exp': now + EXPIRATION_SECONDS})}"
    signature = hmac.new(secret.encode("utf-8"), signing_input.encode("ascii"), digest).digest()
    return f"{signing_input}.{b64url(signature)}"


def install_tokens() -> None:
    secret = jwt_secret()
    os.environ["PARITY_USER_TOKEN"] = make_token("parity-user", ["ROLE_USER"], secret)
    os.environ["PARITY_ADMIN_TOKEN"] = make_token("parity-admin", ["ROLE_ADMIN"], secret)


def main() -> int:
    args = sys.argv[1:]
    if not args or args[0] not in {"capture", "check"}:
        print(__doc__)
        return 2
    try:
        install_tokens()
    except (OSError, RuntimeError) as error:
        print(f"ERROR: {error}", file=sys.stderr)
        return 2

    print("Tokens de paridad generados en memoria (no se muestran).")
    return subprocess.call([sys.executable, str(ROOT / "parity" / "capture.py"), *args], cwd=ROOT)


if __name__ == "__main__":
    sys.exit(main())
