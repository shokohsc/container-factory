#!/usr/bin/env python3
"""
Container Factory: Validate tool

Validates image metadata.yaml against the container standards.
"""

import argparse
import re
import sys
import yaml
from pathlib import Path


REQUIRED_FIELDS = [
    "name",
    "source",
    "language",
    "base_template",
    "uid",
    "gid",
]

VALID_TEMPLATES = {"alpine", "debian", "distroless", "scratch"}

SECURITY_UID_MIN = 1000

VALID_NAME_RE = re.compile(r'^[a-zA-Z0-9_-]+$')


def validate_metadata(path: str) -> list[str]:
    errors = []

    with open(path) as f:
        try:
            spec = yaml.safe_load(f)
        except yaml.YAMLError as e:
            return [f"Invalid YAML: {e}"]

    if not isinstance(spec, dict):
        return ["Metadata must be a dictionary"]

    for field in REQUIRED_FIELDS:
        if field not in spec:
            errors.append(f"Missing required field: {field}")

    if "name" in spec and not isinstance(spec["name"], str):
        errors.append("Field 'name' must be a string")
    elif "name" in spec and not VALID_NAME_RE.match(spec["name"]):
        errors.append(f"Invalid name '{spec['name']}'. Use only [a-zA-Z0-9_-]")

    base = spec.get("base_template", "")
    if base not in VALID_TEMPLATES:
        errors.append(f"Invalid base_template '{base}'. Must be one of: {', '.join(sorted(VALID_TEMPLATES))}")

    uid = spec.get("uid", 0)
    if uid == 0:
        errors.append("uid must be non-root (uid=0 is not allowed)")
    elif uid < SECURITY_UID_MIN:
        errors.append(f"uid {uid} is below minimum recommended UID {SECURITY_UID_MIN}")

    gid = spec.get("gid", 0)
    if gid == 0:
        errors.append("gid must be non-root (gid=0 is not allowed)")

    if spec.get("base_template") in ("distroless", "scratch"):
        if spec.get("runtime_packages"):
            errors.append(f"Runtime packages not allowed with base template '{base}'")

    ports = spec.get("ports", [])
    if not isinstance(ports, list):
        errors.append("Field 'ports' must be a list")
    for p in (ports or []):
        if not isinstance(p, int):
            errors.append(f"Invalid port value: {p}")

    return errors


def main():
    parser = argparse.ArgumentParser(description="Container Factory - Validate metadata")
    parser.add_argument("metadata", help="Path to metadata.yaml")
    parser.add_argument("--quiet", action="store_true", help="Only output errors")

    args = parser.parse_args()

    path = Path(args.metadata)
    if not path.exists():
        print(f"Error: {path} not found", file=sys.stderr)
        sys.exit(1)

    errors = validate_metadata(str(path))

    if errors:
        for err in errors:
            print(f"ERROR: {err}", file=sys.stderr)
        sys.exit(1)

    if not args.quiet:
        print(f"Validation passed: {path}")


if __name__ == "__main__":
    main()
