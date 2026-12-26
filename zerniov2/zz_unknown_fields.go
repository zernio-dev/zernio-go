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
	"math"
	"reflect"
	"slices"
	"strings"

	"gopkg.in/validator.v2"
)

// validateVariant is the validator the oneOf wrappers pass to fitVariant. The
// generator imports validator in no model when useOneOfDiscriminatorLookup is
// on (scripts/generate-v2.sh), so the wrappers cannot name it themselves.
func validateVariant(value interface{}) error {
	return validator.Validate(value)
}

// fitVariant returns a negative score for a mismatch. Lower scores win.
// As with an explicit OpenAPI discriminator, a matching tag selects the
// branch without applying the generator's regexp validator to Go values.
func fitVariant[T any](data []byte, dst **T, validate func(interface{}) error) int {
	*dst = nil
	value := new(T)
	if err := json.Unmarshal(data, value); err != nil {
		return -1
	}
	// A nested union has no wire fields of its own. Score the selected
	// model, e.g. FinishedJob inside a job webhook.
	typ := selectedModel(reflect.ValueOf(value).Elem())
	score := 0
	switch typ.Kind() {
	case reflect.Map:
		// Prefer any matching typed model to a catch-all map.
		score = math.MaxInt
	case reflect.String:
		// Prefer a successfully decoded date-time to a plain string.
		score = 1
	case reflect.Struct:
		var keys map[string]json.RawMessage
		if json.Unmarshal(data, &keys) == nil {
			tagged, matches := matchDiscriminator(typ, keys)
			if !matches {
				return -1
			}
			if tagged {
				validate = nil
			}
			fields, _ := jsonFieldNames(typ)
			unknown := 0
			for key := range keys {
				if !fields[key] {
					unknown++
				}
			}
			if unknown == len(keys) {
				return -1
			}
			score = 2 * unknown
			// In an anyOf tie, prefer a model with required fields over
			// an all-optional alternative accepting the same input.
			if validate == nil && !tagged && !hasRequiredField(typ) {
				score++
			}
		}
	}
	if validate != nil && validate(value) != nil {
		return -1
	}
	*dst = value
	return score
}

func selectedModel(v reflect.Value) reflect.Type {
	if v.Kind() == reflect.Struct {
		for i := 0; i < v.NumField(); i++ {
			field := v.Field(i)
			if field.Kind() != reflect.Pointer || v.Type().Field(i).Tag.Get("json") != "" {
				break
			}
			if !field.IsNil() {
				return selectedModel(field.Elem())
			}
		}
	}
	return v.Type()
}

func hasRequiredField(typ reflect.Type) bool {
	for i := 0; i < typ.NumField(); i++ {
		if tag := typ.Field(i).Tag.Get("json"); tag != "" && !strings.Contains(tag, ",omitempty") {
			return true
		}
	}
	return false
}

// Compare the wire value so false and missing keys are distinct.
func matchDiscriminator(typ reflect.Type, keys map[string]json.RawMessage) (tagged, matches bool) {
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		tag := field.Tag.Get("union")
		if tag == "" {
			continue
		}
		tagged = true
		key, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		var allowed []any
		var actual any
		if json.Unmarshal([]byte(tag), &allowed) != nil || json.Unmarshal(keys[key], &actual) != nil ||
			!slices.ContainsFunc(allowed, func(v any) bool { return reflect.DeepEqual(v, actual) }) {
			return true, false
		}
	}
	return tagged, true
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
