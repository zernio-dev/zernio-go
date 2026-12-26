"""Preserve implicit discriminators that the Go generator otherwise discards."""
import json
import sys

spec = json.load(sys.stdin)


def resolve(schema):
    ref = schema.get("$ref", "")
    if ref.startswith("#/components/schemas/"):
        return spec["components"]["schemas"][ref.split("/")[-1]]
    return schema


def annotate(node):
    if isinstance(node, list):
        for item in node:
            annotate(item)
    if not isinstance(node, dict):
        return
    for child in node.values():
        annotate(child)

    # Look only at required fields shared by the alternatives. Constants and
    # disjoint enum sets (e.g. connection platforms) both identify a branch.
    for keyword in ("oneOf", "anyOf"):
        branches = [resolve(b) for b in node.get(keyword, []) if b.get("type") != "null"]
        if len(branches) < 2:
            continue
        required = set.intersection(*(set(b.get("required", [])) for b in branches))
        for key in sorted(required):
            fields = [b.get("properties", {}).get(key, {}) for b in branches]
            choices = [[f["const"]] if "const" in f else f.get("enum", []) for f in fields]
            values = [json.dumps(v, sort_keys=True) for group in choices for v in group]
            if not all(choices) or len(set(values)) != len(values):
                continue
            for field, values in zip(fields, choices):
                encoded = json.dumps(values, separators=(",", ":"))
                field["x-go-custom-tag"] = "union:" + json.dumps(encoded).replace("`", r"\x60")


annotate(spec)
json.dump(spec, sys.stdout)
