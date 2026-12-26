"""Check both the operation table and the Go requests against a v2 spec."""
import json
from pathlib import Path
import re
import subprocess
import sys

target = Path(__file__).resolve().parents[1] / "zerniov2"
if len(sys.argv) > 1:
    spec = json.loads(Path(sys.argv[1]).read_text())
else:
    spec = json.loads(subprocess.check_output([
        "curl", "-fsSL", "--retry", "5", "--retry-all-errors", "--max-time", "60",
        "https://zernio.com/openapi-v2.json",
    ]))
methods = {"get", "put", "post", "delete", "patch", "head", "options", "trace"}
expected = {
    (method.upper(), path)
    for path, item in spec["paths"].items()
    for method in item if method in methods
}
if not expected:
    sys.exit("Empty v2 operation list")


def check(name, routes):
    actual = set(routes)
    print(f"{name}: {len(actual & expected)}/{len(expected)} in {spec['info']['version']}")
    if actual != expected:
        for label, diff in (("missing", expected - actual), ("extra", actual - expected)):
            for method, path in sorted(diff):
                print(f"{label} {method} {path}", file=sys.stderr)
        sys.exit(f"v2 coverage mismatch in {name}")


table = (target / "zz_operations_gen.go").read_text()
check("Operation table", re.findall(r'method:\s+"(\w+)", path:\s+"([^"]+)"', table))

# The table is built directly from the spec. Verify that the client itself
# also sends each method and path, without pairing lines across functions.
requests = []
for source in target.glob("api_*.go"):
    for function in source.read_text().split("\nfunc "):
        verb = re.search(r"localVarHTTPMethod\s+= http.Method(\w+)", function)
        if verb:
            route = re.search(r'localVarPath := localBasePath \+ "([^"]+)"', function)
            if not route:
                sys.exit(f"Cannot determine request path in {source.name}")
            requests.append((verb[1].upper(), route[1]))
check("Generated requests", requests)

# Detect a stale or incomplete test registry independently of the receiver
# name used by the templates in generate-v2.sh.
models = set()
for source in target.glob("model_*.go"):
    text = source.read_text()
    if "fitVariant(" in text:
        models.add(re.search(r"^type (\w+) struct", text, re.MULTILINE)[1])
registry = (target / "zz_unions_gen_test.go").read_text()
tested = set(re.findall(r"(\w+)\{\},", registry))
if not models or models != tested:
    sys.exit(f"Union test registry mismatch: {sorted(models ^ tested)}")
print(f"Union models covered by round-trip tests: {len(tested)}")
