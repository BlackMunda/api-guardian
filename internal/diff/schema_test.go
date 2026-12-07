package diff

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

// A self-referencing schema must terminate and still expose its fields.
func TestFlattenHandlesRecursiveSchemas(t *testing.T) {
	const spec = `
openapi: 3.0.3
info: {title: T, version: 1.0.0}
paths: {}
components:
  schemas:
    Node:
      type: object
      required: [name]
      properties:
        name: {type: string}
        children:
          type: array
          items: {$ref: "#/components/schemas/Node"}
`
	doc, err := openapi3.NewLoader().LoadFromData([]byte(spec))
	if err != nil {
		t.Fatal(err)
	}
	got := flatten(doc.Components.Schemas["Node"])

	for path, wantType := range map[string]string{
		"name":       "string",
		"children":   "array",
		"children[]": "object",
	} {
		if got[path].Type != wantType {
			t.Errorf("%s: type = %q, want %q", path, got[path].Type, wantType)
		}
	}
	if !got["name"].Required {
		t.Error("name should be required")
	}
}

func TestParentOf(t *testing.T) {
	for in, want := range map[string]string{
		"a": "", "a.b": "a", "a[]": "a", "a[].b": "a[]", "a.b[]": "a.b", "[].id": "[]",
	} {
		if got := parentOf(in); got != want {
			t.Errorf("parentOf(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestNormalizePath(t *testing.T) {
	if normalizePath("/users/{id}/orders/{oid}") != "/users/{}/orders/{}" {
		t.Error("path parameters should be normalized")
	}
}
