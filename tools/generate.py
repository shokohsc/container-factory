#!/usr/bin/env python3
"""
Container Factory: Generate tool

Handles:
- analyze: Detect language/runtime from upstream source
- generate: Produce structured JSON spec via LLM
- render: Render Dockerfile from spec + template
"""

import argparse
import json
import os
import re
import subprocess
import sys
import yaml
from pathlib import Path

from jinja2 import Template

IMAGES_DIR = Path("images")
TEMPLATES_DIR = Path("templates")
PROMPTS_DIR = Path("prompts")

VALID_NAME_RE = re.compile(r'^[a-zA-Z0-9_-]+$')


def validate_name(name: str):
    if not VALID_NAME_RE.match(name):
        print(f"Error: Invalid name '{name}'. Use only [a-zA-Z0-9_-]", file=sys.stderr)
        sys.exit(1)


def detect_language(source_dir: str) -> str:
    files = set()
    for root, dirs, filenames in os.walk(source_dir):
        if ".git" in root:
            continue
        files.update(filenames)
    extensions = {f.split(".")[-1] for f in files if "." in f}

    score = {}
    if "Cargo.toml" in files:
        score["rust"] = 10
    if "go.mod" in files or "go.sum" in files:
        score["go"] = 10
    if "package.json" in files:
        try:
            with open(os.path.join(source_dir, "package.json")) as f:
                pkg = json.load(f)
            if pkg.get("type") == "module" or "dependencies" in pkg:
                score["node"] = 10
        except (json.JSONDecodeError, OSError):
            pass
    if "pyproject.toml" in files or "setup.py" in files or "requirements.txt" in files:
        score["python"] = 10
    if "Makefile" in files or "CMakeLists.txt" in files:
        score.setdefault("c", 0)
        score["c"] += 3
    if "pom.xml" in files or "build.gradle" in files:
        score["java"] = 10
    if "Gemfile" in files:
        score["ruby"] = 10

    for ext, lang in [
        (".rs", "rust"),
        (".go", "go"),
        (".ts", "node"),
        (".js", "node"),
        (".py", "python"),
        (".c", "c"),
        (".cpp", "c"),
        (".java", "java"),
        (".rb", "ruby"),
    ]:
        if ext in {f".{e}" for e in extensions}:
            if lang not in score:
                score[lang] = 0
            score[lang] += 2

    return max(score, key=score.get) if score else "unknown"


def cmd_analyze(args):
    validate_name(args.name)
    lang = detect_language(args.source)
    print(json.dumps({"name": args.name, "language": lang}, indent=2))


def cmd_generate(args):
    validate_name(args.name)
    spec = {
        "name": args.name,
        "version": "latest",
        "description": f"{args.name} container image",
        "source": args.source,
        "license": "MIT",
        "language": args.language,
        "runtime_type": "binary",
        "base_template": "distroless",
        "builder_image": "golang:1.23-alpine",
        "runtime_image": "gcr.io/distroless/static-debian12",
        "alpine_version": "3.20",
        "debian_version": "bookworm",
        "build_command": "",
        "binary_name": args.name,
        "binary_path": f"/app/{args.name}",
        "build_deps": [],
        "runtime_packages": [],
        "uid": 65532,
        "gid": 65532,
        "app_user": "app",
        "ports": [],
        "volumes": [],
        "healthcheck": "",
        "config_dir": "",
        "default_args": [],
        "env": {},
    }

    if args.language == "rust":
        spec["builder_image"] = "rust:1.77-alpine"
        spec["runtime_image"] = "gcr.io/distroless/cc-debian12"
        spec["build_deps"] = ["build-base", "pkgconfig", "openssl-dev"]
        spec["build_command"] = f"cargo build --release --bin {args.name} && cp target/release/{args.name} /app/{args.name}"
    elif args.language == "go":
        spec["builder_image"] = "golang:1.23-alpine"
        spec["runtime_image"] = "gcr.io/distroless/static-debian12"
        spec["build_deps"] = ["build-base", "git"]
        spec["build_command"] = f"CGO_ENABLED=0 go build -o /app/{args.name} ."
    elif args.language == "node":
        spec["base_template"] = "alpine"
        spec["runtime_image"] = ""
        spec["builder_image"] = "node:22-alpine"
        spec["build_deps"] = ["python3", "make", "g++"]
        spec["build_command"] = "npm ci --omit=dev"
        spec["runtime_type"] = "interpreted"
        spec["runtime_packages"] = ["nodejs"]
        spec["healthcheck"] = "node /healthcheck.js"
    elif args.language == "python":
        spec["base_template"] = "alpine"
        spec["runtime_image"] = ""
        spec["builder_image"] = "python:3.12-alpine"
        spec["build_command"] = "pip install --no-cache-dir -r requirements.txt"
        spec["runtime_type"] = "interpreted"
        spec["runtime_packages"] = ["python3"]
        spec["healthcheck"] = "python -c 'import urllib.request; urllib.request.urlopen(\"http://localhost:8000/health\")'"

    image_dir = IMAGES_DIR / args.name
    image_dir.mkdir(parents=True, exist_ok=True)

    with open(image_dir / "metadata.yaml", "w") as f:
        yaml.dump(spec, f, default_flow_style=False, sort_keys=False)

    print(f"Generated spec for {args.name} at {image_dir / 'metadata.yaml'}")
    print(json.dumps(spec, indent=2))


def cmd_render(args):
    validate_name(args.name)
    spec_path = IMAGES_DIR / args.name / "metadata.yaml"
    if not spec_path.exists():
        print(f"Error: {spec_path} not found. Run 'generate' first.", file=sys.stderr)
        sys.exit(1)

    with open(spec_path) as f:
        spec = yaml.safe_load(f)

    template_name = spec.get("base_template", "distroless")
    template_path = TEMPLATES_DIR / template_name / "Dockerfile.j2"

    if not template_path.exists():
        print(f"Error: Template {template_path} not found.", file=sys.stderr)
        sys.exit(1)

    ports = spec.get("ports", [])
    if not isinstance(ports, list):
        print("Error: 'ports' must be a list", file=sys.stderr)
        sys.exit(1)
    for p in ports:
        if not isinstance(p, int):
            print(f"Error: Invalid port value: {p}", file=sys.stderr)
            sys.exit(1)

    volumes = spec.get("volumes", [])
    if not isinstance(volumes, list):
        print("Error: 'volumes' must be a list", file=sys.stderr)
        sys.exit(1)

    template = Template(template_path.read_text())
    rendered = template.render(**spec)

    output_path = IMAGES_DIR / args.name / "Dockerfile"
    with open(output_path, "w") as f:
        f.write(rendered)

    print(f"Rendered Dockerfile at {output_path}")


def main():
    parser = argparse.ArgumentParser(description="Container Factory - Image Generator")
    subparsers = parser.add_subparsers(dest="command")

    analyze_parser = subparsers.add_parser("analyze")
    analyze_parser.add_argument("--source", required=True)
    analyze_parser.add_argument("--name", required=True)
    analyze_parser.add_argument("--language", default="auto")

    generate_parser = subparsers.add_parser("generate")
    generate_parser.add_argument("--name", required=True)
    generate_parser.add_argument("--source", required=True)
    generate_parser.add_argument("--language", default="auto")

    render_parser = subparsers.add_parser("render")
    render_parser.add_argument("--name", required=True)

    args = parser.parse_args()

    commands = {
        "analyze": cmd_analyze,
        "generate": cmd_generate,
        "render": cmd_render,
    }

    if args.command in commands:
        commands[args.command](args)
    else:
        parser.print_help()


if __name__ == "__main__":
    main()
