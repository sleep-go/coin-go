#!/usr/bin/env python3
"""Compare Spot REST route strings with Binance's Markdown reference."""
import argparse
import re
from pathlib import Path

PATH = r"/api/v3/[A-Za-z0-9_/]+"
LEGACY = {"POST /api/v3/order/oco"}

def sdk_routes(module):
    constants = dict(
        re.findall(r'\b(\w+)\s*=\s*"(' + PATH + ')"',
                   "\n".join(p.read_text() for p in (module / "consts").glob("*.go")))
    )
    routes = set()
    for source in (module / "spot").rglob("*.go"):
        if source.name.endswith("_test.go"):
            continue
        code = source.read_text()
        for verb, value in re.findall(
            r'Method:\s*http.Method(\w+),\s*Path:\s*(?:consts\.)?("?' + PATH + '"?|\w+)',
            code,
        ):
            path = constants.get(value, value.strip('"'))
            if re.fullmatch(PATH, path):
                routes.add(verb.upper() + " " + path)
            elif path == "path" and source.name == "opo.go":
                # Both typed OPO builders delegate to this file's POST helper.
                for url in re.findall(r'\.request\("(' + PATH + ')"\)', code):
                    routes.add(verb.upper() + " " + url)
    return routes

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("reference", type=Path, help="official Binance Spot rest-api.md")
    parser.add_argument("--repo", type=Path, default=Path(__file__).resolve().parents[2])
    args = parser.parse_args()
    routes = set(re.findall(r'^(?:GET|PUT|POST|DELETE) ' + PATH, args.reference.read_text(), re.M))
    if not routes:
        parser.error("no routes found; expected official Spot REST Markdown")
    current = routes - LEGACY
    actual = sdk_routes(args.repo / "binance")
    missing = current - actual
    print(f"Current documented routes: {len(current & actual)}/{len(current)}; old routes excluded: {len(routes & LEGACY)}")
    for route in sorted(missing):
        print(f"missing: {route}")
    for route in sorted(actual - routes):
        print(f"outside reference: {route}")
    return bool(missing)

if __name__ == "__main__":
    raise SystemExit(main())
