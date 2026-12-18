// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package resource

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/doitintl/terraform-plugin-codegen-spec/resource"

	"github.com/doitintl/terraform-plugin-codegen-framework/internal/schema"
)

func TestWriteOnlyAttributes(t *testing.T) {
	t.Parallel()

	const child = `"attributes":[{"name":"key","string":{"computed_optional_required":"required","sensitive":true,"write_only":true}}]`
	const collection = `,"element_type":{"string":{}}`
	const nestedCollection = `,"nested_object":{` + child + `}`
	for kind, tc := range map[string]struct {
		extra    string
		children int
	}{
		"bool": {}, "float64": {}, "int64": {}, "number": {}, "string": {},
		"list":          {collection, 0},
		"map":           {collection, 0},
		"object":        {`,"attribute_types":[{"name":"key","string":{}}]`, 0},
		"single_nested": {"," + child, 1},
		"list_nested":   {nestedCollection, 1},
		"map_nested":    {nestedCollection, 1},
	} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()

			// Only vary the parent's flag. A write-only child is valid with either parent.
			attribute := func(flag string) schema.GeneratorAttribute {
				t.Helper()
				input := fmt.Sprintf(`{"name":"secret",%q:{"computed_optional_required":"optional"%s%s}}`, kind, tc.extra, flag)
				var a resource.Attribute
				if err := json.Unmarshal([]byte(input), &a); err != nil {
					t.Fatal(err)
				}
				g, err := NewAttribute(a)
				if err != nil {
					t.Fatal(err)
				}
				return g
			}

			omitted := attribute("")
			disabled := attribute(`,"write_only":false`)
			enabled := attribute(`,"write_only":true`)
			if !omitted.Equal(disabled) || enabled.Equal(disabled) {
				t.Fatal("attribute equality does not reflect write-only status")
			}

			for _, test := range []struct {
				attr schema.GeneratorAttribute
				want bool
			}{{omitted, false}, {disabled, false}, {enabled, true}} {
				g, want := test.attr, test.want
				rendered, err := g.Schema("secret")
				if err != nil {
					t.Fatal(err)
				}
				count := tc.children
				if want {
					count++
				}
				if strings.Count(rendered, "WriteOnly: true,") != count || strings.Contains(rendered, "WriteOnly: false") {
					t.Errorf("expected %d write-only attributes in %s", count, rendered)
				}
				if strings.Count(rendered, "Sensitive: true,") != tc.children {
					t.Errorf("only the nested key should be sensitive in %s", rendered)
				}
				field, err := g.ModelField("secret")
				if err != nil {
					t.Fatal(err)
				}
				if strings.Contains(field.String(), "req.Config") != want {
					t.Errorf("unexpected model field comment in %s", field)
				}
			}
		})
	}
}
