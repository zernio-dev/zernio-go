# Rewrites valid spec shapes that openapi-generator 7.23.0 (go) turns
# into code that does not compile.
#
# 1. anyOf [<primitive>, {type: null}] becomes <primitive> with type
#    [<type>, "null"]. The generator deduplicates structurally identical inline
#    schemas into one instance, and simplifying the anyOf marks that instance
#    nullable. Every identical schema then turns nullable too: the items of
#    PATCH /audiences/{audienceId} urlContains ({string, 1..100}, shared with the
#    nullable adAccountId of POST /tracking/ad-account-links) generated an
#    `ArrayOf*string *[]*string` field. The type-array form is the same schema
#    and is not simplified in place. The outer description and default win
#    over the member's. A null default is dropped: the anyOf ignored it, the
#    primitive would print it as a bare `null`. An enum keeps no null member;
#    the generated Nullable types do not check enum values, and this spec only
#    feeds the generator.
#
# 2. A default on an anyOf/oneOf the generator keeps as a wrapper struct is
#    dropped. The generator writes the default as a bare literal
#    (`var x Wrapper = NONE` for POST /ad-accounts endAdvertiser). Unions of
#    const/enum members fold into one enum or primitive and keep their default.
#    A request default is applied by the API anyway.
#
# 3. A null-only property generates a literal `nil` Go type (AdDarkPostAnswer.ad).
#    Use a map whose zero value encodes as JSON null. An unconstrained schema
#    would omit the key when nil, even for required fields. Keep null branches
#    inside unions intact for the generator's nullable type handling.
def primitive: type == "object" and (.type | type) == "string"
  and (.type | IN("string", "number", "integer", "boolean"))
  and (has("$ref") or has("anyOf") or has("oneOf") or has("allOf") | not);
def null_schema: . == {"type": "null"};
def foldable: has("const") or has("enum") or null_schema;

walk(
  if type == "object" and (.anyOf | type) == "array" and (.anyOf | length) == 2
     and (.anyOf | any(null_schema)) and (.anyOf | any(primitive))
  then (.anyOf | map(select(null_schema | not))[0]) as $member
    | $member + del(.anyOf) + {type: [$member.type, "null"]}
    | if has("default") and .default == null then del(.default) else . end
  else . end
  | if type == "object" and has("default")
       and (((.anyOf // .oneOf) | type) == "array")
       and ((.anyOf // .oneOf) | all(foldable) | not)
    then del(.default) else . end
  | if type == "object" and (.properties | type) == "object"
    then .properties |= map_values(
      if type == "object" and .type == "null" then .type = "object" | .additionalProperties = true else . end
    )
    else . end
)
