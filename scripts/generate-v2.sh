#!/usr/bin/env bash
set -euo pipefail

spec="${1:?usage: scripts/generate-v2.sh <openapi-v2.sdk.json>}"
jar="${OPENAPI_GENERATOR_JAR:?set OPENAPI_GENERATOR_JAR to the openapi-generator-cli 7.23.0 jar}"
java_bin="${JAVA:-java}"
root="$(cd "$(dirname "$0")/.." && pwd)"
target="$root/zerniov2"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

jq -f "$root/scripts/inline-map-alias-refs.jq" "$spec" \
  | jq -f "$root/scripts/tolerate-unknown-fields.jq" \
  | jq -f "$root/scripts/generator-workarounds.jq" > "$work/spec.json"

# useOneOfDiscriminatorLookup: a oneOf with a discriminator (Post.platforms
# legs, which differ only by their platform const) is decoded by that value;
# matched by fit alone, every leg fits a payload equally and the decode fails.
"$java_bin" ${JAVA_OPTS:--Xmx2500m} -jar "$jar" generate \
  -i "$work/spec.json" \
  -g go \
  -o "$work/out" \
  -t "$root/templates/go" \
  --skip-validate-spec \
  --global-property apiTests=false,modelTests=false,apiDocs=false,modelDocs=false \
  --additional-properties=packageName=zerniov2,structPrefix=true,enumClassPrefix=true,withGoMod=false,disallowAdditionalPropertiesIfNotPresent=false,useOneOfDiscriminatorLookup=true \
  --git-user-id=zernio-dev \
  --git-repo-id=zernio-go > "$work/generator.log" 2>&1 || { cat "$work/generator.log"; exit 1; }

if compgen -G "$work/out/zz_*.go" > /dev/null; then
  echo "generated file uses the hand-written zz_ prefix" >&2
  exit 1
fi

mkdir -p "$target"
find "$target" -maxdepth 1 -name '*.go' ! -name 'zz_*' -delete
cp "$work/out"/*.go "$target/"
jq -r -f "$root/scripts/v2-operations.jq" "$spec" > "$target/zz_operations_gen.go"
gofmt -w "$target"
echo "Generated zerniov2 from $spec"
