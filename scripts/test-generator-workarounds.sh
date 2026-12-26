#!/usr/bin/env bash
set -euo pipefail

# Null-only fields need a Go type, but a null union member carries information.
actual=$(jq -f "$(dirname "$0")/generator-workarounds.jq" <<'JSON'
{
  "required": ["ad"],
  "properties": {
    "ad": {"type":"null"},
    "darkPost": {"properties":{"adId":{"type":"null","description":"Always null"}}},
    "accountId": {"anyOf":[{"type":"string"},{"type":"null"}]},
    "result": {"anyOf":[{"$ref":"#/components/schemas/Ad"},{"type":"null"}]}
  }
}
JSON
)

jq -e '
  .required == ["ad"] and
  .properties.ad == {"type":"object","additionalProperties":true} and
  .properties.darkPost.properties.adId == {"type":"object","additionalProperties":true,"description":"Always null"} and
  .properties.accountId == {"type":["string","null"]} and
  .properties.result.anyOf == [{"$ref":"#/components/schemas/Ad"},{"type":"null"}]
' <<< "$actual" > /dev/null
