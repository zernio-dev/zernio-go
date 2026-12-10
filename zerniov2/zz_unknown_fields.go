package zerniov2

// Hand-written (zz_ prefix): the generator never writes this file.
//
// The API adds response fields without a version bump. The generated models
// keep any key they do not know in AdditionalProperties (the specs are fed to
// the generator with additionalProperties: false removed), and the oneOf and
// anyOf wrappers (templates/go/model_oneof.mustache, model_anyof.mustache)
// pick their variant with the helpers below instead of strict decoding, which
// used to fail the whole response on any new field.

import (
	"encoding/json"
	"reflect"
	"strings"

	"gopkg.in/validator.v2"
)

// validateVariant is the validator the oneOf wrappers pass to fitVariant. The
// generator imports validator in no model when useOneOfDiscriminatorLookup is
// on (scripts/generate-v2.sh), so the wrappers cannot name it themselves.
func validateVariant(value interface{}) error {
	return validator.Validate(value)
}

// fitVariant decodes data into *dst and scores how well the variant fits:
// -1 when it does not match, otherwise the number of top-level keys of data
// the variant has no field for. A variant that decodes to an empty value or
// matches none of the keys of a non-empty object does not match, as before.
func fitVariant[T any](data []byte, dst **T, validate func(interface{}) error) int {
	*dst = nil
	value := new(T)
	if err := json.Unmarshal(data, value); err != nil {
		return -1
	}
	if encoded, _ := json.Marshal(value); string(encoded) == "{}" {
		return -1
	}
	if validate != nil {
		if err := validate(value); err != nil {
			return -1
		}
	}
	unknown := 0
	if fields, ok := jsonFieldNames(reflect.TypeOf(value).Elem()); ok {
		var keys map[string]json.RawMessage
		if json.Unmarshal(data, &keys) == nil {
			for key := range keys {
				if !fields[key] {
					unknown++
				}
			}
			if len(keys) > 0 && unknown == len(keys) {
				return -1
			}
		}
	}
	*dst = value
	return unknown
}

// bestFit returns the index of the lowest non-negative score, or -1 when
// nothing matched. ambiguous is true when two scores tie for the lowest and
// firstWins is false (oneOf); with firstWins (anyOf) the earlier one wins.
func bestFit(scores []int, firstWins bool) (winner int, ambiguous bool) {
	winner = -1
	for index, score := range scores {
		if score < 0 {
			continue
		}
		switch {
		case winner < 0 || score < scores[winner]:
			winner, ambiguous = index, false
		case score == scores[winner] && !firstWins:
			ambiguous = true
		}
	}
	return winner, ambiguous
}

// jsonFieldNames lists the JSON keys a struct type decodes, following
// embedded structs. ok is false for anything that is not a struct.
func jsonFieldNames(t reflect.Type) (names map[string]bool, ok bool) {
	if t.Kind() != reflect.Struct {
		return nil, false
	}
	names = map[string]bool{}
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		tag := field.Tag.Get("json")
		if tag == "-" {
			continue
		}
		name, _, _ := strings.Cut(tag, ",")
		if field.Anonymous && name == "" {
			embedded := field.Type
			if embedded.Kind() == reflect.Pointer {
				embedded = embedded.Elem()
			}
			if inner, isStruct := jsonFieldNames(embedded); isStruct {
				for key := range inner {
					names[key] = true
				}
				continue
			}
		}
		if !field.IsExported() || field.Name == "AdditionalProperties" {
			continue
		}
		if name == "" {
			name = field.Name
		}
		names[name] = true
	}
	return names, true
}
