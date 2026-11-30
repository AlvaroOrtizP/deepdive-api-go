#!/usr/bin/env python3
"""Genera copias ordenadas de las migraciones Flyway para la BD de paridad.

Postgres ejecuta /docker-entrypoint-initdb.d en orden alfabetico, que no coincide
con el orden de Flyway (V10 would ir antes que V2). Por eso se generan prefijos
numericos 01, 02, ... que respetan el orden de versiones.
"""
from __future__ import annotations

import re
import shutil
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
SOURCE = (
    ROOT.parent
    / "deepdive-api"
    / "boot"
    / "src"
    / "main"
    / "resources"
    / "db"
    / "migration"
)
TARGET = ROOT / "parity" / "fixtures" / "schema"
SEED = ROOT / "parity" / "fixtures" / "seed_parity.sql"
VERSION = re.compile(r"^V(\d+(?:\.\d+)*)__")


def sort_key(path: Path) -> tuple[int, ...]:
    match = VERSION.match(path.name)
    if not match:
        return (9999,)
    return tuple(int(part) for part in match.group(1).split("."))


def decode(path: Path) -> str:
    raw = path.read_bytes()
    for encoding in ("utf-8", "cp1252", "latin-1"):
        try:
            return raw.decode(encoding)
        except UnicodeDecodeError:
            continue
    return raw.decode("utf-8", errors="replace")


def main() -> int:
    if not SOURCE.is_dir():
        print(f"ERROR: no existe el directorio de migraciones: {SOURCE}")
        return 1

    files = sorted(SOURCE.glob("V*.sql"), key=sort_key)
    if TARGET.exists():
        for old in TARGET.glob("*.sql"):
            old.unlink()
    TARGET.mkdir(parents=True, exist_ok=True)

    for index, path in enumerate(files, start=1):
        destination = TARGET / f"{index:02d}__{path.name}"
        destination.write_text(decode(path), encoding="utf-8", newline="\n")
        print(f"{index:02d}  {path.name}")

    try:
        relative = TARGET.relative_to(ROOT)
    except ValueError:
        relative = TARGET
    if SEED.is_file():
        destination = TARGET / f"{len(files) + 1:02d}__seed_parity.sql"
        shutil.copyfile(SEED, destination)
        print(f"{len(files) + 1:02d}  seed_parity.sql")
    else:
        print(f"AVISO: no existe {SEED}")

    print(f"OK: {len(files)} migraciones y el seed preparados en {relative}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
