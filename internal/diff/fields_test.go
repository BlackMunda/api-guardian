package diff

import (
	"fmt"
	"reflect"
	"sort"
	"testing"
)

func run(dir direction, base, pr map[string]field) []string {
	c := &collector{path: "/x", method: "GET"}
	compareFields(c, "scope", dir, base, pr)
	var out []string
	for _, ch := range c.changes {
		out = append(out, fmt.Sprintf("%s:%s", ch.Kind, ch.Location))
	}
	sort.Strings(out)
	return out
}

// The same edit must be classified differently for requests and responses.
func TestCompareFieldsDirection(t *testing.T) {
	str := func(req bool) field { return field{Type: "string", Required: req} }

	cases := []struct {
		name     string
		dir      direction
		base, pr map[string]field
		want     []string
	}{
		{"request: new required field breaks", request,
			map[string]field{}, map[string]field{"a": str(true)},
			[]string{"request_field_added_required:scope.a"}},
		{"request: new optional field is safe", request,
			map[string]field{}, map[string]field{"a": str(false)},
			[]string{"request_field_added_optional:scope.a"}},
		{"request: optional -> required breaks", request,
			map[string]field{"a": str(false)}, map[string]field{"a": str(true)},
			[]string{"request_field_made_required:scope.a"}},
		{"request: removing a field is ignored", request,
			map[string]field{"a": str(true)}, map[string]field{},
			nil},
		{"response: new field is safe", response,
			map[string]field{}, map[string]field{"a": str(true)},
			[]string{"response_field_added:scope.a"}},
		{"response: removed field breaks", response,
			map[string]field{"a": str(true)}, map[string]field{},
			[]string{"response_field_removed:scope.a"}},
		{"response: required -> optional breaks", response,
			map[string]field{"a": str(true)}, map[string]field{"a": str(false)},
			[]string{"response_field_made_optional:scope.a"}},
		{"response: optional -> required is harmless", response,
			map[string]field{"a": str(false)}, map[string]field{"a": str(true)},
			nil},
		{"type change breaks in both directions", request,
			map[string]field{"a": {Type: "integer"}}, map[string]field{"a": {Type: "string"}},
			[]string{"field_type_changed:scope.a"}},
		{"children of a new parent are not reported separately", request,
			map[string]field{}, map[string]field{"a": {Type: "object"}, "a.b": str(true)},
			[]string{"request_field_added_optional:scope.a"}},
		{"children of a removed parent are not reported separately", response,
			map[string]field{"a": {Type: "object"}, "a.b": str(true)}, map[string]field{},
			[]string{"response_field_removed:scope.a"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := run(tc.dir, tc.base, tc.pr); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestLocation(t *testing.T) {
	if location("response.200", "email") != "response.200.email" {
		t.Error("named field should be joined with a dot")
	}
	if location("response.200", "[].id") != "response.200[].id" {
		t.Error("root-array paths should attach without a dot")
	}
}
