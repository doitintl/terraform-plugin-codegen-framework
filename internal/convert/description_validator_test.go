// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package convert

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/hashicorp/terraform-plugin-codegen-spec/code"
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
			name:        "Aliased mapvalidator KeysAre OneOf should not append",
			initialDesc: new("Map keys"),
			validators: NewValidators(ValidatorTypeMap, specschema.CustomValidators{
				{
					Imports: []code.Import{
						{
							Alias: new("mv"),
							Path:  "github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator",
						},
						{
							Path: "github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator",
						},
					},
					SchemaDefinition: "mv.KeysAre(\nstringvalidator.OneOf(\n\"k1\",\n\"k2\",\n),\n)",
				},
			}),
			expectedDesc: "Map keys",
		},
		{
			name:        "Aliased mapvalidator shadowing stringvalidator before stringvalidator aliased",
			initialDesc: new("Map keys"),
			validators: NewValidators(ValidatorTypeMap, specschema.CustomValidators{
				{
					Imports: []code.Import{
						{
							Alias: new("stringvalidator"),
							Path:  "github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator",
						},
						{
							Alias: new("sv"),
							Path:  "github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator",
						},
					},
					SchemaDefinition: "stringvalidator.KeysAre(\nsv.OneOf(\n\"k1\",\n\"k2\",\n),\n)",
				},
			}),
			expectedDesc: "Map keys",
		},
		{
			name:        "Aliased stringvalidator OneOf should append",
			initialDesc: new("Statuses"),
			validators: NewValidators(ValidatorTypeList, specschema.CustomValidators{
				{
					Imports: []code.Import{
						{
							Alias: new("lv"),
							Path:  "github.com/hashicorp/terraform-plugin-framework-validators/listvalidator",
						},
						{
							Alias: new("sv"),
							Path:  "github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator",
						},
					},
					SchemaDefinition: "lv.ValueStringsAre(\nsv.OneOf(\n\"open\",\n\"closed\",\n),\n)",
				},
			}),
			expectedDesc: "Statuses\nPossible values: `open`, `closed`",
		},
		{
			name:        "Non-validator import shadowing stringvalidator should not append",
			initialDesc: new("Custom"),
			validators: NewValidators(ValidatorTypeString, specschema.CustomValidators{
				{
					Imports: []code.Import{
						{
							Path: "example.com/custom/stringvalidator",
						},
					},
					SchemaDefinition: `stringvalidator.OneOf("a", "b")`,
				},
			}),
			expectedDesc: "Custom",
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
			name:        "Int64 OneOf with non-decimal literals",
			initialDesc: new("Mask"),
			validators: NewValidators(ValidatorTypeInt64, specschema.CustomValidators{
				{
					SchemaDefinition: "int64validator.OneOf(010, 0o10, 0x10, -0x10, 0b101, 1_000)",
				},
			}),
			expectedDesc: "Mask\nPossible values: `8`, `8`, `16`, `-16`, `5`, `1000`",
		},
		{
			name:        "Int64 OneOf with integral float constants",
			initialDesc: new("Numbers"),
			validators: NewValidators(ValidatorTypeInt64, specschema.CustomValidators{
				{
					SchemaDefinition: "int64validator.OneOf(1, 2.0, 1e3, 0x1p4, -2.0, 9223372036854775807.0, 2.5)",
				},
			}),
			expectedDesc: "Numbers\nPossible values: `1`, `2`, `1000`, `16`, `-2`, `9223372036854775807`",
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
			name:        "Float64 OneOf with non-decimal and scientific literals",
			initialDesc: new("Floats"),
			validators: NewValidators(ValidatorTypeFloat64, specschema.CustomValidators{
				{
					SchemaDefinition: "float64validator.OneOf(010, 0x10, 0x1.fp3, -0x1.8p1, 1_000.5, 1e3)",
				},
			}),
			expectedDesc: "Floats\nPossible values: `8`, `16`, `15.5`, `-3`, `1000.5`, `1000`",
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
