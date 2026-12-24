#!/usr/bin/env python3
"""Validate every published JSON artifact against its JSON Schema."""
import json
import pathlib
import sys

try:
    from jsonschema import Draft7Validator
except ImportError:  # pragma: no cover
    print("jsonschema is required: pip install jsonschema", file=sys.stderr)
    sys.exit(2)

ROOT = pathlib.Path(__file__).resolve().parent.parent
SCHEMAS = ROOT / "schemas"
API = ROOT / "api"


def load(name):
    return json.loads((SCHEMAS / name).read_text(encoding="utf-8"))


def validate(value, schema, label, errors):
    v = Draft7Validator(schema)
    for e in sorted(v.iter_errors(value), key=lambda x: list(x.path)):
        loc = "/".join(str(p) for p in e.path) or "(root)"
        errors.append(f"{label}: {loc}: {e.message}")


def main():
    errors = []
    files = 0

    def check_json(path, schema_name):
        nonlocal files
        if not path.exists():
            errors.append(f"missing file: {path.relative_to(ROOT)}")
            return
        files += 1
        try:
            data = json.loads(path.read_text(encoding="utf-8"))
        except Exception as exc:
            errors.append(f"invalid JSON {path.relative_to(ROOT)}: {exc}")
            return
        validate(data, load(schema_name), str(path.relative_to(ROOT)), errors)

    check_json(API / "manifest.json", "manifest.schema.json")
    check_json(API / "status.json", "status.schema.json")
    check_json(API / "history.json", "history.schema.json")
    check_json(API / "healthy.json", "healthy.schema.json")

    mapping = {
        "tvbox.json": "tvbox.schema.json",
        "moontv.json": "moontv.schema.json",
        "libretv.json": "libretv.schema.json",
        "list.json": "clientlist.schema.json",
        "healthy.json": "healthy.schema.json",
    }
    buckets = ["", "lite", "18plus", "18plus/lite", "adult", "adult/lite"]
    for bucket in buckets:
        base = API / bucket
        for name, schema in mapping.items():
            check_json(base / name, schema)

    # Manifest checksums must cover every published file and match bytes.
    import hashlib

    manifest_path = API / "manifest.json"
    if manifest_path.exists():
        manifest = json.loads(manifest_path.read_text(encoding="utf-8"))
        listed = {f["path"] for f in manifest.get("files", [])}
        for rel in sorted(listed):
            p = ROOT / rel
            if not p.exists():
                errors.append(f"manifest lists missing file: {rel}")
                continue
            data = p.read_bytes()
            digest = hashlib.sha256(data).hexdigest()
            entry = next(f for f in manifest["files"] if f["path"] == rel)
            if entry["sha256"] != digest or entry["size"] != len(data):
                errors.append(f"manifest checksum mismatch: {rel}")
        for p in sorted(API.rglob("*")):
            if not p.is_file():
                continue
            rel = p.relative_to(ROOT).as_posix()
            if rel == "api/manifest.json" or p.name == "dashboard.html":
                continue
            if rel not in listed:
                errors.append(f"manifest does not list file: {rel}")

    if errors:
        print(f"schema validation failed with {len(errors)} error(s):", file=sys.stderr)
        for e in errors[:40]:
            print("  -", e, file=sys.stderr)
        return 1
    print(f"schema validation passed: {files} files")
    return 0


if __name__ == "__main__":
    sys.exit(main())