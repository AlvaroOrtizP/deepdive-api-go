#!/usr/bin/env python3
"""Sincroniza el contrato y verifica que las cuatro copias sean identicas."""
from __future__ import annotations

import hashlib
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
    / "contracts"
    / "swagger.yml"
)
TARGETS = [ROOT / "api" / "swagger.yaml", ROOT.parent / "deepdive-doc" / "swagger.yml"]
MIRRORS = [ROOT.parent / "deepdive-web" / "swagger.yml"]


def sha256(path: Path) -> str:
    return hashlib.sha256(path.read_bytes()).hexdigest()


def display(path: Path) -> str:
    try:
        return str(path.relative_to(ROOT))
    except ValueError:
        return str(path)


def main() -> int:
    if not SOURCE.is_file():
        print(f"ERROR: no existe el contrato fuente: {SOURCE}")
        return 1

    for target in TARGETS:
        target.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(SOURCE, target)
        print(f"copiado -> {display(target)}")

    all_paths = [SOURCE, *TARGETS, *MIRRORS]
    hashes = {str(path): sha256(path) for path in all_paths if path.is_file()}
    missing = [str(path) for path in all_paths if not path.is_file()]

    for path, digest in hashes.items():
        print(f"{digest[:12]}  {path}")

    if missing:
        print("ERROR: faltan copias: " + ", ".join(missing))
        return 1
    if len(set(hashes.values())) != 1:
        print("ERROR: las copias del contrato no son identicas")
        return 1

    print("OK: las 4 copias del contrato son identicas")
    return 0


if __name__ == "__main__":
    sys.exit(main())
