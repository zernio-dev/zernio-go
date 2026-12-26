package zerniov2

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestWebsiteExclusion(t *testing.T) {
	var exclusion GoogleAdsExclusionInput
	if err := json.Unmarshal([]byte(`{"type":"website","value":"example.org"}`), &exclusion); err != nil {
		t.Fatal(err)
	}
	if v := exclusion.GoogleAdsExclusionInputOneOf; v == nil || v.Value != "example.org" {
		t.Fatalf("wrong website variant: %T", exclusion.GetActualInstance())
	}
	if err := json.Unmarshal([]byte(`{"type":"unknown","value":"example.org"}`), &exclusion); err == nil {
		t.Fatal("accepted unknown exclusion type")
	}
}

// Build a wire sample from the required fields, including discriminators, of
// each generated branch. Nested unions use their first branch and are also
// tested independently. These fixtures exercise codecs, not API validation.
func unionSample(t *testing.T, typ reflect.Type) any {
	t.Helper()
	switch typ.Kind() {
	case reflect.Pointer:
		return unionSample(t, typ.Elem())
	case reflect.String:
		return "example"
	case reflect.Bool:
		return true
	case reflect.Float32, reflect.Float64, reflect.Int32, reflect.Int64, reflect.Int:
		return 1
	case reflect.Slice:
		return []any{}
	case reflect.Map:
		return map[string]any{"example": unionSample(t, typ.Elem())}
	case reflect.Interface:
		return "example"
	case reflect.Struct:
		if typ == reflect.TypeOf(time.Time{}) {
			return "2026-01-02T03:04:05Z"
		}
		if strings.HasPrefix(typ.Name(), "Nullable") {
			return nil
		}
		if typ.Field(0).Tag.Get("json") == "" && typ.Field(0).Type.Kind() == reflect.Pointer {
			return unionSample(t, typ.Field(0).Type)
		}
		required := hasRequiredField(typ)
		obj := map[string]any{}
		for i := 0; i < typ.NumField(); i++ {
			field := typ.Field(i)
			name, opts, _ := strings.Cut(field.Tag.Get("json"), ",")
			if name == "" || (opts == "omitempty" && required) {
				continue
			}
			if tag := field.Tag.Get("union"); tag != "" {
				var values []any
				if err := json.Unmarshal([]byte(tag), &values); err != nil {
					t.Fatal(err)
				}
				obj[name] = values[0]
			} else {
				obj[name] = unionSample(t, field.Type)
			}
		}
		return obj
	}
	t.Fatalf("unsupported type %v", typ)
	return nil
}

func TestAllUnionRoundTrips(t *testing.T) {
	if len(unionModels) == 0 {
		t.Fatal("no generated unions")
	}
	for _, model := range unionModels {
		typ := reflect.TypeOf(model)
		for i := 0; i < typ.NumField(); i++ {
			branch := typ.Field(i)
			t.Run(typ.Name()+"/"+branch.Name, func(t *testing.T) {
				input, err := json.Marshal(unionSample(t, branch.Type))
				if err != nil {
					t.Fatal(err)
				}
				dst := reflect.New(typ)
				if err := json.Unmarshal(input, dst.Interface()); err != nil {
					t.Fatal(err)
				}
				if dst.Elem().Field(i).IsNil() {
					t.Error("wrong variant")
				}
				output, err := json.Marshal(dst.Interface())
				if err != nil {
					t.Fatal(err)
				}
				var before, after any
				if json.Unmarshal(input, &before) != nil || json.Unmarshal(output, &after) != nil || !reflect.DeepEqual(before, after) {
					t.Errorf("round trip changed %s to %s", input, output)
				}
			})
		}
	}
}
