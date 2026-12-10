# Opens every closed object schema to unknown keys before generation.
#
# The go generator decodes a model with DisallowUnknownFields unless it sees
# additionalProperties as true, so one field the API added to a response
# failed the whole call. With disallowAdditionalPropertiesIfNotPresent=false
# (set on the generator) and this pass, every model keeps the keys it does not
# know in AdditionalProperties instead. The API still validates requests.
#
# false becomes true rather than being deleted: a schema that differed from
# another only by `false` would otherwise be deduplicated into it by the
# generator, renaming public types.
walk(if type == "object" and .additionalProperties == false then .additionalProperties = true else . end)
