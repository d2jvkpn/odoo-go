#!/usr/bin/env python3
"""Disable Odoo inventory tracking on all product templates. Requires PyYAML."""

import argparse
import json
import sys
from pathlib import Path
from urllib.error import HTTPError
from urllib.request import Request, urlopen


def load_connection(target):
    try:
        import yaml
    except ImportError:
        raise RuntimeError("Install PyYAML with python3 -m pip install PyYAML") from None

    path, separator, section = target.partition(":")
    section = section if separator else "odoo"
    try:
        connections = yaml.safe_load(Path(path).read_text(encoding="utf-8"))
    except yaml.YAMLError:
        raise ValueError(f"Invalid YAML in {path}") from None
    connection = connections.get(section) if isinstance(connections, dict) else None
    if not isinstance(connection, dict):
        raise ValueError(f"Missing connection section {section!r} in {path}")
    for field in ("base_url", "api_key"):
        value = connection.get(field)
        if not isinstance(value, str) or not value.strip():
            raise ValueError(f"Set {section}.{field} in {path}")
    return connection


class ProductTemplates:
    def __init__(self, connection):
        self.url = connection["base_url"].rstrip("/") + "/json/2/product.template"
        self.headers = {
            "Authorization": "Bearer " + connection["api_key"],
            "Content-Type": "application/json",
        }
        if connection.get("db"):
            self.headers["X-Odoo-Database"] = connection["db"]

    def call(self, method, payload):
        request = Request(
            f"{self.url}/{method}",
            data=json.dumps(payload).encode("utf-8"),
            headers=self.headers,
            method="POST",
        )
        try:
            with urlopen(request, timeout=60) as response:
                return json.load(response)
        except HTTPError as error:
            try:
                detail = json.load(error)
            except ValueError:
                detail = None
            message = detail.get("message") if isinstance(detail, dict) else None
            raise RuntimeError(f"{method} failed (HTTP {error.code}): {message or error.reason}") from None

    def snapshot(self):
        records = {}
        last_id = 0
        while True:
            page = self.call("search_read", {
                "domain": [["id", ">", last_id]],
                "fields": ["id", "active", "is_storable"],
                "order": "id",
                "limit": 500,
                "context": {"active_test": False},
            })
            if not page:
                return records
            records.update((record["id"], record) for record in page)
            last_id = page[-1]["id"]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--target", required=True, metavar="YAML[:SECTION]",
                        help="Odoo connection file and optional section (default section: odoo)")
    parser.add_argument("--apply", action="store_true",
                        help="write changes; omit this flag to preview the scope")
    args = parser.parse_args()

    templates = ProductTemplates(load_connection(args.target))
    before = templates.snapshot()
    enabled = [record_id for record_id, record in before.items() if record["is_storable"]]
    archived = sum(not record["active"] for record in before.values())
    print(f"{args.target}: {len(before)} templates ({archived} archived), "
          f"{len(enabled)} tracking inventory", flush=True)
    if not args.apply:
        print("Preview only. Use --apply to disable inventory tracking.")
        return 0

    if enabled:
        try:
            templates.call("write", {"ids": enabled, "vals": {"is_storable": False}})
        except (OSError, RuntimeError, ValueError) as error:
            print(f"Write error: {error}. Reading back the current state.", file=sys.stderr)

    after = templates.snapshot()
    remaining = sum(record["is_storable"] for record in after.values())
    closed = sum(record_id in after and not after[record_id]["is_storable"] for record_id in enabled)
    missing = len(before.keys() - after.keys())
    print(f"Verified {len(after)} templates: {closed} disabled, {remaining} still tracking, "
          f"{missing} missing since the initial read.")
    return 1 if remaining or missing else 0


if __name__ == "__main__":
    try:
        sys.exit(main())
    except (OSError, RuntimeError, ValueError) as error:
        sys.exit(str(error))
