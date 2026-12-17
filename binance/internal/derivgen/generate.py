"""Emit concrete, context-first Go methods from checked-in wire manifests."""
import json
import pathlib
import re
import subprocess
import sys

HERE = pathlib.Path(__file__).resolve().parent


def field(key):
    special = {"a":"AggregateTradeID","p":"Price","q":"Quantity","f":"FirstTradeID","l":"LastTradeID","T":"Time","E":"EventTime","m":"BuyerMaker","ps":"Pair"}
    if key in special:
        return special[key]
    key = re.sub(r"Id(?=$|[A-Z]|s$)", "ID", key)
    return key[0].upper() + key[1:]


def result_type(schema, name, structs):
    if isinstance(schema, list):
        return "[]" + result_type(schema[0], name, structs)
    if isinstance(schema, str):
        return schema
    if not schema:
        return "struct{}"
    parts = []
    for key, val in schema.items():
        prop = field(key)
        typ = result_type(val, name + prop, structs)
        parts.append(f'{prop} {typ} `json:"{key}"`')
    structs.append("type " + name + " struct {\n" + "\n".join(parts) + "\n}")
    return name


def params_type(schema, name, structs):
    parts = []
    for key, val in schema.items():
        if isinstance(val, list):
            typ = "[]" + params_type(val[0], name + "Item", structs)
            required = True
        else:
            required = val.endswith("!")
            typ = val.rstrip("!")
            if typ == "decimal":
                typ = "string"
            if not required and typ in ("int64", "bool"):
                typ = "*" + typ
        tag = key if required else key + ",omitempty"
        parts.append(f'{field(key)} {typ} `json:"{tag}"`')
    structs.append("type " + name + " struct {\n" + "\n".join(parts) + "\n}")
    return name


def array_type(typ):
    return isinstance(typ, list) or typ.startswith("[]")


def array_checks(op):
    schema = op["params"]
    arrays = {key for key, typ in schema.items() if array_type(typ)}
    max_items = op.get("arrayMaxItems", {})
    required_one_of = op.get("requireOneOfArrays", [])
    if not (set(max_items) | set(required_one_of)) <= arrays:
        raise ValueError(f'{op["name"]}: constraints must name array parameters')
    if any(type(maximum) is not int or maximum < 1 for maximum in max_items.values()):
        raise ValueError(f'{op["name"]}: array maxima must be positive integers')

    checks = []
    if required_one_of:
        empty = " && ".join(f'len(p.{field(key)}) == 0' for key in required_one_of)
        names = " or ".join(required_one_of)
        checks.append(f'if {empty} {{return out, fmt.Errorf("{op["name"]}: at least one of {names} must be non-empty")}}')
    for key, typ in schema.items():
        if not array_type(typ):
            continue
        required = isinstance(typ, list) or typ.endswith("!")
        length = f'len(p.{field(key)})'
        if required:
            checks.append(f'if {length} == 0 {{return out, fmt.Errorf("{op["name"]}: {key} must not be empty")}}')
        if key in max_items:
            maximum = max_items[key]
            checks.append(f'if {length} > {maximum} {{return out, fmt.Errorf("{op["name"]}: {key} contains %d items; maximum is {maximum}", {length})}}')
    return checks


def nonblank_checks(op):
    schema = op["params"]
    checks = []
    nested = {}

    def field_check(key, typ, ref, label, extra=""):
        if typ not in ("string!", "decimal!"):
            raise ValueError(f'{op["name"]}: nonBlankParams must name required text or decimal fields')
        return f'if strings.TrimSpace({ref}.{field(key)}) == "" {{ return out, fmt.Errorf("{op["name"]}: {label} is required"{extra}) }}'

    for key in op.get("nonBlankParams", []):
        parent, sep, child = key.partition(".")
        if not sep:
            checks.append(field_check(key, schema.get(key), "p", key))
        else:
            items = schema.get(parent)
            if not isinstance(items, list):
                raise ValueError(f'{op["name"]}: {parent} is not an array of objects')
            nested.setdefault(parent, []).append(field_check(child, items[0].get(child), "item", f'{parent}[%d].{child}', ", i"))
    for parent, item_checks in nested.items():
        checks.append(f'for i, item := range p.{field(parent)} {{')
        checks.extend(item_checks)
        checks.append("}")
    return checks


def one_of_fields_checks(op):
    checks = []
    for parent, keys in op.get("requireOneOfFields", {}).items():
        schema, ref, label, extra = op["params"], "p", "", ""
        if parent:
            items = schema.get(parent)
            if not isinstance(items, list):
                raise ValueError(f'{op["name"]}: {parent} is not an array of objects')
            schema, ref, label, extra = items[0], "item", f'{parent}[%d]: ', ", i"
            checks.append(f'for i, item := range p.{field(parent)} {{')
        if len(keys) < 2:
            raise ValueError(f'{op["name"]}: requireOneOfFields needs at least two alternatives')
        empty = []
        for key in keys:
            value = f'{ref}.{field(key)}'
            typ = schema.get(key)
            if typ in ("string", "decimal"):
                empty.append(f'strings.TrimSpace({value}) == ""')
            elif typ in ("int64", "bool"):
                empty.append(f'{value} == nil')
            else:
                raise ValueError(f'{op["name"]}: {key} is not an optional scalar field')
        condition, names = " && ".join(empty), " or ".join(keys)
        checks.append(f'if {condition} {{return out, fmt.Errorf("{op["name"]}: {label}{names} is required"{extra})}}')
        if parent:
            checks.append("}")
    return checks


def operation(op):
    name, path, verb = op["name"], op["path"], op["method"]
    if verb not in ("GET", "POST", "PUT", "DELETE"):
        raise ValueError(verb)
    auth = {"signed": "Signed", "key": "APIKey", "public": "Public"}[op["auth"]]
    structs = []
    result = result_type(op["result"], name + "Result", structs)
    signature = "ctx context.Context"
    body = array_checks(op) + nonblank_checks(op) + one_of_fields_checks(op)
    body.append(f'req := &binance.Request{{Method: "{verb}", Path: "{path}"}}')
    if op["params"]:
        params = params_type(op["params"], name + "Params", structs)
        signature += ", p " + params
        for key, typ in op["params"].items():
            value = "p." + field(key)
            if array_type(typ):
                body.append(f'if len({value}) > 0 {{')
                body.append(f'b,err := json.Marshal({value}); if err!=nil {{return out, err}}')
                body.append(f'req.SetParam("{key}", string(b))')
                body.append("}")
            elif typ.endswith("!"):
                body.append(f'req.SetParam("{key}", {value})')
            elif typ in ("int64", "bool"):
                body.append(f'if {value} != nil {{req.SetParam("{key}", *{value})}}')
            else:
                body.append(f'if {value} != "" {{req.SetParam("{key}", {value})}}')
    body.append(f'return derivrest.Call[{result}](ctx, c.client, req, derivrest.{auth})')
    label = f'// {name} sends {verb} {path} ({op["auth"]}).'
    if verb != "GET":
        label += "\n// This operation changes server state. It is never retried automatically by this package."
    structs.append(f'{label}\nfunc (c *Client) {name}({signature}) (out {result}, err error) {{\n' + "\n".join(body) + "\n}")
    return "\n\n".join(structs)


def generate(package):
    if package not in ("coinm", "options"):
        raise ValueError(package)
    target = HERE.parent.parent / package
    ops = json.loads((HERE / (package + ".json")).read_text())
    assert len(ops) == len({(op["method"], op["path"]) for op in ops})
    for group in sorted(set(op["section"] for op in ops)):
        body = "\n\n".join(operation(op) for op in ops if op["section"] == group)
        imports = ['"context"', '', '"github.com/sleep-go/coin-go/binance"', '"github.com/sleep-go/coin-go/binance/internal/derivrest"']
        if "strings." in body:
            imports.insert(1, '"strings"')
        if "fmt." in body:
            imports.insert(1, '"fmt"')
        if "json." in body:
            imports.insert(1, '"encoding/json"')
        source = "// Code generated by binance/internal/derivgen; DO NOT EDIT.\n\npackage " + package
        source += "\n\nimport (\n" + "\n".join(imports) + "\n)\n\n" + body + "\n"
        out = target / (group.replace("-", "_") + "_gen.go")
        out.write_bytes(subprocess.check_output(["gofmt"], input=source.encode()))


if __name__ == "__main__":
    for product in sys.argv[1:] or [p.stem for p in HERE.glob("*.json")]:
        generate(product)
