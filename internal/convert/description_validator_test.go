// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package convert

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	specschema "github.com/hashicorp/terraform-plugin-codegen-spec/schema"
)

func TestDescription_AppendValidators(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		initialDesc  *string
		validators   Validators
		expectedDesc string
	}{
		{
			name:        "Empty description, simple OneOf",
			initialDesc: nil,
			validators: NewValidators(ValidatorTypeString, specschema.CustomValidators{
				{
					SchemaDefinition: `stringvalidator.OneOf("a", "b")`,
				},
			}),
			expectedDesc: "Possible values: `a`, `b`",
		},
		{
			name:        "Existing description, simple OneOf",
			initialDesc: new("Some description."),
			validators: NewValidators(ValidatorTypeString, specschema.CustomValidators{
				{
					SchemaDefinition: `stringvalidator.OneOf("foo", "bar")`,
				},
			}),
			expectedDesc: "Some description.\nPossible values: `foo`, `bar`",
		},
		{
			name:        "Multiline OneOf",
			initialDesc: new("Desc"),
			validators: NewValidators(ValidatorTypeString, specschema.CustomValidators{
				{
					SchemaDefinition: `stringvalidator.OneOf(
"val1",
"val2",
)`,
				},
			}),
			expectedDesc: "Desc\nPossible values: `val1`, `val2`",
		},
		{
			name:        "Commas inside quotes",
			initialDesc: new("Desc"),
			validators: NewValidators(ValidatorTypeString, specschema.CustomValidators{
				{
					SchemaDefinition: `stringvalidator.OneOf("a,b", "c")`,
				},
			}),
			expectedDesc: "Desc\nPossible values: `a,b`, `c`",
		},
		{
			name:        "No OneOf",
			initialDesc: new("Desc"),
			validators: NewValidators(ValidatorTypeString, specschema.CustomValidators{
				{
					SchemaDefinition: `stringvalidator.LengthAtLeast(1)`,
				},
			}),
			expectedDesc: "Desc",
		},
		{
			name:        "Multiple OneOf (should append both)",
			initialDesc: new("Desc"),
			validators: NewValidators(ValidatorTypeString, specschema.CustomValidators{
				{
					SchemaDefinition: `stringvalidator.OneOf("a", "b")`,
				},
				{
					// This case is artificial, usually there's only one OneOf, but good to test behavior
					SchemaDefinition: `stringvalidator.OneOf("c", "d")`,
				},
			}),
			expectedDesc: "Desc\nPossible values: `a`, `b`\nPossible values: `c`, `d`",
		},
		{
			name:        "List ValueStringsAre with nil description",
			initialDesc: nil,
			validators: NewValidators(ValidatorTypeList, specschema.CustomValidators{
				{
					SchemaDefinition: "listvalidator.ValueStringsAre(\nstringvalidator.OneOf(\n\"monday\",\n\"tuesday\",\n),\n)",
				},
			}),
			expectedDesc: "Possible values: `monday`, `tuesday`",
		},
		{
			name:        "List ValueStringsAre with existing description",
			initialDesc: new("Days of the week."),
			validators: NewValidators(ValidatorTypeList, specschema.CustomValidators{
				{
					SchemaDefinition: "listvalidator.ValueStringsAre(\nstringvalidator.OneOf(\n\"monday\",\n\"tuesday\",\n),\n)",
				},
			}),
			expectedDesc: "Days of the week.\nPossible values: `monday`, `tuesday`",
		},
		{
			name:        "Set ValueStringsAre with multiple validators",
			initialDesc: new("Tags"),
			validators: NewValidators(ValidatorTypeSet, specschema.CustomValidators{
				{
					SchemaDefinition: "setvalidator.ValueStringsAre(\nstringvalidator.UTF8LengthAtLeast(2),\nstringvalidator.OneOf(\n\"a\",\n\"b\",\n),\n)",
				},
			}),
			expectedDesc: "Tags\nPossible values: `a`, `b`",
		},
		{
			name:        "Map ValueStringsAre",
			initialDesc: new("Permissions"),
			validators: NewValidators(ValidatorTypeMap, specschema.CustomValidators{
				{
					SchemaDefinition: "mapvalidator.ValueStringsAre(\nstringvalidator.OneOf(\n\"read\",\n\"write\",\n),\n)",
				},
			}),
			expectedDesc: "Permissions\nPossible values: `read`, `write`",
		},
		{
			name:        "Nested ValueListsAre ValueStringsAre",
			initialDesc: new("Nested"),
			validators: NewValidators(ValidatorTypeList, specschema.CustomValidators{
				{
					SchemaDefinition: "listvalidator.ValueListsAre(\nlistvalidator.ValueStringsAre(\nstringvalidator.OneOf(\n\"a\",\n\"b\",\n),\n),\n)",
				},
			}),
			expectedDesc: "Nested\nPossible values: `a`, `b`",
		},
		{
			name:        "Map KeysAre OneOf should not append",
			initialDesc: new("Map keys"),
			validators: NewValidators(ValidatorTypeMap, specschema.CustomValidators{
				{
					SchemaDefinition: "mapvalidator.KeysAre(\nstringvalidator.OneOf(\n\"k1\",\n\"k2\",\n),\n)",
				},
			}),
			expectedDesc: "Map keys",
		},
		{
			name:        "Nil custom validator entry should not panic",
			initialDesc: new("Desc"),
			validators: NewValidators(ValidatorTypeList, specschema.CustomValidators{
				nil,
				{
					SchemaDefinition: `listvalidator.ValueStringsAre(stringvalidator.OneOf("x", "y"))`,
				},
			}),
			expectedDesc: "Desc\nPossible values: `x`, `y`",
		},
		{
			name:        "Duplicate OneOf already present in description",
			initialDesc: new("Desc\nPossible values: `a`, `b`"),
			validators: NewValidators(ValidatorTypeList, specschema.CustomValidators{
				{
					SchemaDefinition: `listvalidator.ValueStringsAre(stringvalidator.OneOf("a", "b"))`,
				},
			}),
			expectedDesc: "Desc\nPossible values: `a`, `b`",
		},
		{
			name:        "Int64 OneOf with signed integers",
			initialDesc: new("Numbers"),
			validators: NewValidators(ValidatorTypeInt64, specschema.CustomValidators{
				{
					SchemaDefinition: "int64validator.OneOf(-10, 0, +10)",
				},
			}),
			expectedDesc: "Numbers\nPossible values: `-10`, `0`, `10`",
		},
		{
			name:        "List ValueInt64sAre OneOf",
			initialDesc: nil,
			validators: NewValidators(ValidatorTypeList, specschema.CustomValidators{
				{
					SchemaDefinition: "listvalidator.ValueInt64sAre(\nint64validator.OneOf(\n1,\n2,\n5,\n),\n)",
				},
			}),
			expectedDesc: "Possible values: `1`, `2`, `5`",
		},
		{
			name:        "Float64 OneOf with negative and integer-formatted floats",
			initialDesc: new("Floats"),
			validators: NewValidators(ValidatorTypeFloat64, specschema.CustomValidators{
				{
					SchemaDefinition: "float64validator.OneOf(-1.5, 1, 2.5)",
				},
			}),
			expectedDesc: "Floats\nPossible values: `-1.5`, `1`, `2.5`",
		},
		{
			name:        "Set ValueFloat64sAre OneOf",
			initialDesc: nil,
			validators: NewValidators(ValidatorTypeSet, specschema.CustomValidators{
				{
					SchemaDefinition: "setvalidator.ValueFloat64sAre(\nfloat64validator.OneOf(\n1.5,\n2.5,\n),\n)",
				},
			}),
			expectedDesc: "Possible values: `1.5`, `2.5`",
		},
		{
			name:        "Map ValueFloat64sAre OneOf",
			initialDesc: nil,
			validators: NewValidators(ValidatorTypeMap, specschema.CustomValidators{
				{
					SchemaDefinition: "mapvalidator.ValueFloat64sAre(\nfloat64validator.OneOf(\n0.5,\n),\n)",
				},
			}),
			expectedDesc: "Possible values: `0.5`",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			d := NewDescription(tt.initialDesc)
			d.AppendValidators(tt.validators)

			got := d.Description()
			if diff := cmp.Diff(tt.expectedDesc, got); diff != "" {
				t.Errorf("AppendValidators() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestDescription_AppendValidators_PreservesNilAndCallerString(t *testing.T) {
	t.Parallel()

	t.Run("nil description with non-OneOf validator keeps Schema empty", func(t *testing.T) {
		t.Parallel()

		d := NewDescription(nil)
		d.AppendValidators(NewValidators(ValidatorTypeList, specschema.CustomValidators{
			{
				SchemaDefinition: `listvalidator.SizeAtLeast(1)`,
			},
		}))

		if len(d.Schema()) != 0 {
			t.Errorf("expected empty schema for nil description with non-OneOf validator, got %q", d.Schema())
		}
	})

	t.Run("does not mutate caller string pointer in place", func(t *testing.T) {
		t.Parallel()

		orig := "Original description"
		ptr := &orig
		d := NewDescription(ptr)
		d.AppendValidators(NewValidators(ValidatorTypeList, specschema.CustomValidators{
			{
				SchemaDefinition: `listvalidator.ValueStringsAre(stringvalidator.OneOf("a", "b"))`,
			},
		}))

		if orig != "Original description" {
			t.Errorf("caller string was mutated in place: got %q", orig)
		}
		if diff := cmp.Diff("Original description\nPossible values: `a`, `b`", d.Description()); diff != "" {
			t.Errorf("AppendValidators() mismatch (-want +got):\n%s", diff)
		}
	})
}
