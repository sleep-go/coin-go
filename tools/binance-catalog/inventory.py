"""Reproduce the pinned official Go connector's wire inventory; no API calls."""
import argparse
import csv
import pathlib
import re
import subprocess
import sys
from collections import Counter

REVISION = "d8eb5bacbdef8c8e007020577f41cbadf27128d0"
ROOT = pathlib.Path(__file__).resolve().parent
DOC = re.compile(
    r"/\*\n\s*(\w+) [^\n]*\n\s*([^\n]+)\n\n\s*"
    r"(https://developers\.binance\.com/[^\s]+)\n"
)
EXECUTE = re.compile(r"^func \(a [^\n]+?\) (\w+)Execute\(", re.M)


def products():
    with (ROOT / "products.tsv").open(encoding="utf-8") as f:
        return list(csv.DictReader(f, delimiter="\t"))


def parse(client, protocol, text):
    """Require each documented operation to match an actual Execute method."""
    docs = DOC.findall(text)
    implementations = list(EXECUTE.finditer(text))
    if [op for op, _, _ in docs] != [m.group(1) for m in implementations]:
        raise ValueError(f"{client}/{protocol}: unmatched operation declarations")
    rows = []
    for i, (op, route, url) in enumerate(docs):
        end = implementations[i + 1].start() if i + 1 < len(docs) else len(text)
        body = text[implementations[i].start():end]
        if protocol == "restapi":
            verb, path = route.split(" ", 1)
            if (f"localVarHTTPMethod := http.Method{verb}" not in body or
                    f'localVarPath := a.client.cfg.BasePath + "{path}"' not in body):
                raise ValueError(f"{client}/{op}: HTTP method or route mismatch")
            wire = verb.upper()
        else:
            wire = {"websocketapi": "WS", "websocketstreams": "STREAM"}[protocol]
            if not route.startswith("/") or f'"{route}"[1:]' not in body:
                raise ValueError(f"{client}/{op}: WebSocket route mismatch")
            path = route[1:]
        rows.append((client, wire, path, op, url))
    return rows


def collect(repo):
    def git(*args):
        return subprocess.check_output(["git", "-C", str(repo), *args], text=True)

    rows = []
    files = git("ls-tree", "-r", "--name-only", REVISION, "clients").splitlines()
    for name in files:
        match = re.fullmatch(r"clients/([^/]+)/src/([^/]+)/api_[^/]+\.go", name)
        if match:
            rows.extend(parse(*match.groups(), git("show", f"{REVISION}:{name}")))
    if not rows or len(set(row[:3] for row in rows)) != len(rows):
        raise ValueError("empty or duplicate wire inventory")
    return sorted(rows)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("repo", type=pathlib.Path, help="local binance-connector-go checkout")
    args = parser.parse_args()
    rows = collect(args.repo)
    counts = Counter(row[0] for row in rows)
    for product in products():
        client = product["go_client"]
        actual = counts.get(client, 0)
        if actual != int(product["catalog_count"]):
            print(f'{product["product"]}: catalog {product["catalog_count"]}, connector {actual}', file=sys.stderr)
    print(f"{len(counts)} connector products, {len(rows)} operations", file=sys.stderr)
    writer = csv.writer(sys.stdout, delimiter="\t", lineterminator="\n")
    writer.writerow(["go_client", "method", "endpoint", "operation", "documentation"])
    writer.writerows(rows)


if __name__ == "__main__":
    main()
