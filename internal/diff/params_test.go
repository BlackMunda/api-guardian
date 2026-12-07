package diff

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestCollectParams(t *testing.T) {
	const spec = `
openapi: 3.0.3
info: {title: T, version: 1.0.0}
paths:
  /users/{userId}:
    parameters:
      - {name: userId, in: path, required: true, schema: {type: integer}}
      - {name: verbose, in: query, schema: {type: boolean}}
    get:
      parameters:
        - {name: verbose, in: query, required: true, schema: {type: string}}
      responses:
        "200": {description: OK}
`
	doc, err := openapi3.NewLoader().LoadFromData([]byte(spec))
	if err != nil {
		t.Fatal(err)
	}
	item := doc.Paths.Find("/users/{userId}")
	got := collectParams("/users/{userId}", item, item.Get)

	// Path params are keyed by position, so {id} -> {userId} renames are invisible.
	if p, ok := got["path#0"]; !ok || p.Name != "userId" || !p.Required || p.Type != "integer" {
		t.Errorf("path param not collected by position: %+v", got)
	}
	// Operation-level definitions override path-level ones.
	if p := got["query:verbose"]; !p.Required || p.Type != "string" {
		t.Errorf("operation-level param should override path-level: %+v", p)
	}
}

func TestTemplateNames(t *testing.T) {
	got := templateNames("/a/{x}/b/{y}")
	if len(got) != 2 || got[0] != "x" || got[1] != "y" {
		t.Errorf("got %v", got)
	}
}
