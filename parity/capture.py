#!/usr/bin/env python3
"""Arnes de paridad de la Fase 0.

Captura las respuestas del API Java (baseline) o compara una captura nueva
contra el baseline guardado. Las respuestas se normalizan antes de guardarse:
se ordenan las claves JSON y se sustituyen ids, tokens y marcas de tiempo por
marcadores estables, de modo que dos ejecuciones consecutivas sean identicas.

Uso:
  python parity/capture.py capture [--base-url URL] [--only CASE_ID]
  python parity/capture.py check   [--base-url URL] [--expected DIR]
"""
from __future__ import annotations

import argparse
import difflib
import json
import os
import re
import sys
from pathlib import Path
from typing import Any
from urllib.parse import urljoin

import requests
import yaml

HERE = Path(__file__).resolve().parent
DEFAULT_CASES = HERE / "cases.yaml"
DEFAULT_EXPECTED = HERE / "expected"

SAFE_HEADERS = {
    "cache-control",
    "content-language",
    "content-type",
    "location",
    "retry-after",
    "set-cookie",
    "www-authenticate",
}
TOKEN_COOKIES = {"access_token", "jsessionid", "refresh_token"}

RE_JWT = re.compile(r"\beyJ[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\b")
RE_UUID = re.compile(
    r"\b[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}\b"
)
RE_ISO_DATETIME = re.compile(
    r"\b\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:Z|[+-]\d{2}:?\d{2})?\b"
)
RE_DATE = re.compile(r"\b\d{2}/\d{2}/\d{4}\b")
RE_PATH_PARAM = re.compile(r"\{(\w+)\}")
RE_ID_KEY = re.compile(r"(?:^id$|_id$|[a-z]id$)", re.IGNORECASE)
RE_IMAGE_PATH = re.compile(r"/storage/v1/object/public/deepdive-images/\S+")

TINY_PNG = bytes.fromhex(
    "89504e470d0a1a0a0000000d4948445200000001000000010806000000"
    "1f15c4890000000a49444154789c6300010000050001"
    "0d0a2db40000000049454e44ae426082"
)


def load_yaml(path: Path) -> dict[str, Any]:
    with path.open("r", encoding="utf-8") as handle:
        data = yaml.safe_load(handle)
    if not isinstance(data, dict):
        raise ValueError(f"{path} no contiene un documento YAML valido")
    return data


def is_id_key(key: str) -> bool:
    return bool(RE_ID_KEY.search(key))


def scrub(value: Any, key: str = "", base_url: str = "") -> Any:
    """Sustituye valores dinamicos por marcadores estables."""
    if isinstance(value, dict):
        return {k: scrub(v, k, base_url) for k, v in sorted(value.items())}
    if isinstance(value, list):
        return [scrub(item, key, base_url) for item in value]
    if key.lower() in {"retryafter", "retry_after"} and isinstance(value, (int, float)):
        return "<retry-after>"
    if isinstance(value, float):
        return "<id>" if is_id_key(key) else round(value, 7)
    if isinstance(value, int) and not isinstance(value, bool):
        return "<id>" if is_id_key(key) else value
    if isinstance(value, str):
        text = value
        if base_url and base_url in text:
            text = text.replace(base_url, "<BASE_URL>")
        text = RE_JWT.sub("<jwt>", text)
        text = RE_UUID.sub("<uuid>", text)
        text = RE_ISO_DATETIME.sub("<timestamp>", text)
        text = RE_DATE.sub("<date>", text)
        text = RE_IMAGE_PATH.sub("<image-url>", text)
        if is_id_key(key) and text.isdigit():
            return "<id>"
        return text
    return value


def normalize_headers(headers: Any, base_url: str) -> dict[str, Any]:
    result: dict[str, Any] = {}
    for raw_name, raw_value in headers.items():
        name = raw_name.lower()
        if name not in SAFE_HEADERS:
            continue
        if name == "set-cookie":
            values = []
            for cookie in str(raw_value).split(", "):
                parts = cookie.split(";")
                pair = parts[0].split("=", 1)
                if len(pair) == 2 and pair[0].strip().lower() in TOKEN_COOKIES:
                    parts[0] = f"{pair[0].strip()}=<token>"
                values.append(";".join(part.strip() for part in parts))
            result[name] = sorted(values)
        elif name == "retry-after":
            result[name] = "<retry-after>"
        else:
            result[name] = str(raw_value).replace(base_url, "<BASE_URL>")
    return dict(sorted(result.items()))


def normalize_body(content_type: str, text: str, base_url: str) -> Any:
    if not text:
        return None
    if "json" in content_type.lower():
        try:
            return scrub(json.loads(text), base_url=base_url)
        except json.JSONDecodeError:
            return scrub(text, base_url=base_url)
    if "text/plain" in content_type.lower():
        return text.strip()
    return scrub(text, base_url=base_url)


def merge(*layers: Any) -> dict[str, Any]:
    result: dict[str, Any] = {}
    for layer in layers:
        if isinstance(layer, dict):
            result.update(layer)
    return result


def expand(config: dict[str, Any]) -> list[dict[str, Any]]:
    """Genera una corrida por caso x identidad x variante."""
    defaults = config.get("defaults", {})
    identities = config.get("identities", {})
    runs: list[dict[str, Any]] = []

    for case in config.get("cases", []):
        for identity_name in case.get("identities", ["anonymous"]):
            identity = identities.get(identity_name)
            if identity is None:
                raise ValueError(f"identidad desconocida: {identity_name}")
            for variant_name in case.get("variants", ["happy"]):
                variants = merge(config.get("variants", {}), case.get("variants_map", {}))
                variant = variants.get(variant_name, {})
                params = merge(case.get("path_params"), variant.get("path_params"))
                q = merge(defaults.get("query"), case.get("query"), variant.get("query"))
                headers = merge(
                    defaults.get("headers"),
                    identity.get("headers"),
                    case.get("headers"),
                    variant.get("headers"),
                )
                token_env = identity.get("bearer_env")
                if token_env:
                    headers["Authorization"] = f"Bearer ${{{token_env}}}"
                body = case.get("body")
                if "body" in variant:
                    if variant["body"] is None:
                        body = None
                    else:
                        body = merge(body, variant["body"])
                runs.append(
                    {
                        "case": case["id"],
                        "identity": identity_name,
                        "variant": variant_name,
                        "method": case["method"],
                        "path": RE_PATH_PARAM.sub(
                            lambda m: str(params[m.group(1)]), case["path"]
                        ),
                        "query": dict(sorted(q.items())),
                        "headers": dict(sorted(headers.items())),
                        "body": body or None,
                        "multipart": case.get("multipart"),
                        "repeat": int(variant.get("repeat", 1)),
                        "expect_status": variant.get("expect_status", case.get("expect_status")),
                    }
                )
    return runs


def resolve_tokens(config: dict[str, Any]) -> dict[str, str]:
    tokens: dict[str, str] = {}
    missing: list[str] = []
    for identity in config.get("identities", {}).values():
        name = identity.get("bearer_env")
        if name and name not in tokens:
            value = os.environ.get(name, "")
            if value:
                tokens[name] = value
            else:
                missing.append(name)
    if missing:
        raise RuntimeError(
            "faltan variables de entorno con tokens de prueba: " + ", ".join(sorted(set(missing)))
        )
    return tokens


def execute(session: requests.Session, run: dict[str, Any], tokens: dict[str, str],
            base_url: str, timeout: float) -> dict[str, Any]:
    headers = {
        name: re.sub(r"\$\{(\w+)\}", lambda m: tokens.get(m.group(1), ""), value)
        for name, value in run["headers"].items()
    }
    safe_request_headers = dict(sorted(headers.items()))
    for name in safe_request_headers:
        if name.lower() in {"authorization", "cookie"}:
            safe_request_headers[name] = "<redacted>"

    url = urljoin(base_url + "/", run["path"].lstrip("/"))
    kwargs: dict[str, Any] = {
        "headers": headers,
        "params": run["query"],
        "timeout": timeout,
        "allow_redirects": False,
    }
    multipart = run.get("multipart")
    if multipart:
        files = {
            multipart["file_field"]: (
                multipart.get("file_name", "fixture.jpg"),
                TINY_PNG,
                multipart.get("file_content_type", "image/jpeg"),
            )
        }
        kwargs["files"] = files
        kwargs["data"] = multipart.get("fields", {})
    elif run["body"] is not None:
        kwargs["json"] = run["body"]

    repeat = run.get("repeat", 1)
    response = None
    for _ in range(repeat):
        response = session.request(run["method"], url, **kwargs)
    content_type = response.headers.get("content-type", "")
    request = {
        "method": run["method"],
        "path": run["path"],
        "query": run["query"],
        "headers": safe_request_headers,
        "body": scrub(run["body"], base_url=base_url) if run["body"] is not None else None,
    }
    if repeat > 1:
        request["repeat"] = repeat
    return {
        "case": run["case"],
        "identity": run["identity"],
        "variant": run["variant"],
        "request": request,
        "response": {
            "status": response.status_code,
            "headers": normalize_headers(response.headers, base_url),
            "body": normalize_body(content_type, response.text, base_url),
        },
    }


def snapshot_path(expected_dir: Path, run: dict[str, Any]) -> Path:
    name = f"{run['case']}__{run['identity']}__{run['variant']}.json"
    return expected_dir / name


def expected_status(run: dict[str, Any]) -> int | None:
    expected = run.get("expect_status")
    if isinstance(expected, dict):
        return expected.get(run["identity"], expected.get("default"))
    return expected


def capture(config: dict[str, Any], runs: list[dict[str, Any]], tokens: dict[str, str],
            base_url: str, timeout: float, expected_dir: Path, only: str | None,
            strict: bool = False) -> list[Path]:
    selected = [r for r in runs if not only or only in r["case"]]
    if not selected:
        raise RuntimeError(f"ningun caso coincide con el filtro: {only}")
    expected_dir.mkdir(parents=True, exist_ok=True)
    written: list[Path] = []

    with requests.Session() as session:
        for run in selected:
            snapshot = execute(session, run, tokens, base_url, timeout)
            path = snapshot_path(expected_dir, run)
            path.write_text(
                json.dumps(snapshot, ensure_ascii=False, indent=2, sort_keys=True) + "\n",
                encoding="utf-8",
                newline="\n",
            )
            written.append(path)
            expected = expected_status(run)
            flag = "" if not strict or expected is None or expected == snapshot["response"]["status"] else "  (!)"
            print(
                f"{run['case']:<28} {run['identity']:<10} {run['variant']:<14} "
                f"{snapshot['response']['status']}{flag}"
            )
    return written


def check(runs: list[dict[str, Any]], tokens: dict[str, str], base_url: str,
          timeout: float, expected_dir: Path, only: str | None) -> int:
    mismatches = 0
    compared = 0
    with requests.Session() as session:
        for run in runs:
            if only and only not in run["case"]:
                continue
            path = snapshot_path(expected_dir, run)
            if not path.is_file():
                print(f"FALTA baseline: {path.name}")
                mismatches += 1
                continue
            expected = json.loads(path.read_text(encoding="utf-8"))
            actual = execute(session, run, tokens, base_url, timeout)
            compared += 1
            if actual != expected:
                mismatches += 1
                before = json.dumps(expected, ensure_ascii=False, indent=2, sort_keys=True)
                after = json.dumps(actual, ensure_ascii=False, indent=2, sort_keys=True)
                diff = difflib.unified_diff(
                    before.splitlines(), after.splitlines(),
                    fromfile=f"expected/{path.name}", tofile="actual", lineterm="",
                )
                print("\n".join(diff))
    print(f"comparados: {compared}  diferencias: {mismatches}")
    return 1 if mismatches else 0


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("mode", choices=["capture", "check"])
    parser.add_argument("--base-url", default=os.environ.get("BASE_URL", "http://localhost:8080"))
    parser.add_argument("--cases", type=Path, default=DEFAULT_CASES)
    parser.add_argument("--expected", type=Path, default=DEFAULT_EXPECTED)
    parser.add_argument("--timeout", type=float, default=10.0)
    parser.add_argument("--only", help="filtrar por id de caso (subcadena)")
    parser.add_argument("--strict", action="store_true",
                        help="marcar con (!) los estados que no coincidan con expect_status")
    args = parser.parse_args()

    try:
        config = load_yaml(args.cases)
        runs = expand(config)
        tokens = resolve_tokens(config)
        if args.mode == "capture":
            written = capture(config, runs, tokens, args.base_url, args.timeout,
                              args.expected, args.only, args.strict)
            print(f"OK: {len(written)} instantaneas en {args.expected}")
            return 0
        return check(runs, tokens, args.base_url, args.timeout, args.expected, args.only)
    except (ValueError, RuntimeError, requests.RequestException) as error:
        print(f"ERROR: {error}", file=sys.stderr)
        return 2


if __name__ == "__main__":
    sys.exit(main())
