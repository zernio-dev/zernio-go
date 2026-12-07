def cursor_location:
  if .["x-pagination"] != "cursor" then ""
  elif ([.parameters[]? | select(.in == "query" and .name == "cursor")] | length) > 0 then "query"
  else "body" end;

[
  .paths | to_entries[] | .key as $path
  | .value | to_entries[]
  | select(.key | IN("get", "post", "put", "patch", "delete"))
  | {
      method: (.key | ascii_upcase),
      path: $path,
      idempotencyRequired: (.value["x-idempotency"] == "required"),
      cursor: (.value | cursor_location)
    }
]
| sort_by(.path, .method)
| map("\t{method: \(.method | tojson), path: \(.path | tojson), idempotencyRequired: \(.idempotencyRequired), cursor: \(.cursor | tojson)},")
| "package zerniov2\n\nvar operations = []operation{\n" + join("\n") + "\n}\n"
