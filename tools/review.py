#!/usr/bin/env python3
"""
Container Factory: Review tool

Handles:
- review: Check Dockerfile and metadata against policies
- update-index: Update registry index after publish
"""

import argparse
import json
import os
import re
import sys
import yaml
from datetime import datetime
from pathlib import Path

IMAGES_DIR = Path("images")
REGISTRY_FILE = Path("registry/index.yaml")

PACKAGE_MANAGERS = {"apt", "apt-get", "apk", "yum", "dnf", "pip", "npm", "gem"}


def check_security(spec: dict) -> list[str]:
    issues = []
    uid = spec.get("uid", 0)
    if uid == 0:
        issues.append("Image runs as root (uid=0)")
    runtime_pkgs = set(spec.get("runtime_packages", []))
    found = runtime_pkgs & PACKAGE_MANAGERS
    if found:
        issues.append(f"Package manager(s) found in runtime image: {', '.join(sorted(found))}")
    return issues


def check_labels(dockerfile_path: Path) -> list[str]:
    issues = []
    if not dockerfile_path.exists():
        return ["Dockerfile not found"]
    content = dockerfile_path.read_text()
    required_labels = [
        "org.opencontainers.image.title",
        "org.opencontainers.image.description",
        "org.opencontainers.image.version",
        "org.opencontainers.image.source",
        "org.opencontainers.image.licenses",
    ]
    for label in required_labels:
        if not re.search(rf'^\s*LABEL\s+.*{re.escape(label)}\s*=', content, re.MULTILINE | re.IGNORECASE):
            issues.append(f"Missing required label: {label}")
    return issues


def check_healthcheck(dockerfile_path: Path) -> list[str]:
    content = dockerfile_path.read_text()
    if not re.search(r'^\s*HEALTHCHECK\s', content, re.MULTILINE):
        return ["Missing HEALTHCHECK instruction"]
    return []


def cmd_review(args):
    image_dir = IMAGES_DIR / args.name
    spec_path = image_dir / "metadata.yaml"
    dockerfile_path = image_dir / "Dockerfile"

    if not spec_path.exists():
        print(f"Error: {spec_path} not found.", file=sys.stderr)
        sys.exit(1)
    if not dockerfile_path.exists():
        print(f"Error: {dockerfile_path} not found.", file=sys.stderr)
        sys.exit(1)

    with open(spec_path) as f:
        spec = yaml.safe_load(f)

    all_issues = []
    all_issues.extend(check_security(spec))
    all_issues.extend(check_labels(dockerfile_path))
    all_issues.extend(check_healthcheck(dockerfile_path))

    if all_issues:
        print("Review issues found:")
        for issue in all_issues:
            print(f"  - {issue}")
        if args.fail:
            sys.exit(1)
    else:
        print(f"Review passed for {args.name}")


def cmd_update_index(args):
    if REGISTRY_FILE.exists():
        with open(REGISTRY_FILE) as f:
            index = yaml.safe_load(f) or {}
    else:
        index = {"images": {}, "updated": datetime.utcnow().isoformat() + "Z"}

    if "images" not in index:
        index["images"] = {}

    index["images"][args.name] = {
        "version": args.version,
        "updated": datetime.utcnow().isoformat() + "Z",
    }
    index["updated"] = datetime.utcnow().isoformat() + "Z"

    REGISTRY_FILE.parent.mkdir(parents=True, exist_ok=True)
    with open(REGISTRY_FILE, "w") as f:
        yaml.dump(index, f, default_flow_style=False, sort_keys=False)

    print(f"Updated registry index for {args.name} @ {args.version}")


def main():
    parser = argparse.ArgumentParser(description="Container Factory - Review tool")
    subparsers = parser.add_subparsers(dest="command")

    review_parser = subparsers.add_parser("review")
    review_parser.add_argument("--name", required=True)
    review_parser.add_argument("--fail", action="store_true", help="Exit non-zero on issues")

    index_parser = subparsers.add_parser("update-index")
    index_parser.add_argument("--name", required=True)
    index_parser.add_argument("--version", required=True)

    args = parser.parse_args()

    commands = {
        "review": cmd_review,
        "update-index": cmd_update_index,
    }

    if args.command in commands:
        commands[args.command](args)
    else:
        parser.print_help()


if __name__ == "__main__":
    main()
