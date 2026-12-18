// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package cmd_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/doitintl/terraform-plugin-codegen-framework/internal/cmd"
	"github.com/hashicorp/cli"
)

func TestGenerateResourcesCommand(t *testing.T) {
	t.Parallel()

	testCases := map[string]struct {
		irInputPath   string
		goldenFileDir string
	}{
		"custom_and_external": {
			irInputPath:   "testdata/custom_and_external/ir.json",
			goldenFileDir: "testdata/custom_and_external/resources_output",
		},
		"writeonly": {
			irInputPath:   "testdata/writeonly/ir.json",
			goldenFileDir: "testdata/writeonly/resources_output",
		},
	}
	for name, testCase := range testCases {

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			testOutputDir := t.TempDir()
			mockUi := cli.NewMockUi()
			c := cmd.GenerateResourcesCommand{
				UI: mockUi,
			}

			args := []string{
				"--input", testCase.irInputPath,
				"--package", "generated",
				"--output", testOutputDir,
			}

			exitCode := c.Run(args)
			if exitCode != 0 {
				t.Fatalf("unexpected error running `generate resources` cmd: %s", mockUi.ErrorWriter.String())
			}

			compareDirectories(t, testCase.goldenFileDir, testOutputDir)
		})
	}
}

func TestGenerateResourcesInvalidWriteOnly(t *testing.T) {
	t.Parallel()

	const document = `{"version":"0.2","provider":{"name":"example"},"resources":[{"name":"connection","schema":{%s}}]}`
	const secret = `{"name":"token","string":{"computed_optional_required":"optional","write_only":true}}`
	const nested = `"nested_object":{"attributes":[` + secret + `]}`
	for name, tc := range map[string]struct{ fields, reason string }{
		"computed": {
			`"attributes":[{"name":"token","string":{"computed_optional_required":"computed","write_only":true}}]`,
			"required or optional",
		},
		"computed optional": {
			`"attributes":[{"name":"token","string":{"computed_optional_required":"computed_optional","write_only":true}}]`,
			"required or optional",
		},
		"default": {
			`"attributes":[{"name":"token","string":{"computed_optional_required":"optional","write_only":true,"default":{"static":"x"}}}]`,
			"cannot have a default",
		},
		"computed parent": {
			`"attributes":[{"name":"outer","list_nested":{"computed_optional_required":"computed",` + nested + `}}]`,
			"inside a computed attribute",
		},
		"set attribute": {
			`"attributes":[{"name":"outer","set_nested":{"computed_optional_required":"required",` + nested + `}}]`,
			"inside a set",
		},
		"set block": {
			`"blocks":[{"name":"outer","set_nested":{` + nested + `}}]`,
			"inside a set",
		},
		"mixed children": {
			`"attributes":[{"name":"outer","single_nested":{"computed_optional_required":"required","write_only":true,
				"attributes":[{"name":"token","string":{"computed_optional_required":"optional"}}]}}]`,
			"parent is write-only",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			input := filepath.Join(t.TempDir(), "ir.json")
			if err := os.WriteFile(input, []byte(fmt.Sprintf(document, tc.fields)), 0o600); err != nil {
				t.Fatal(err)
			}

			output := t.TempDir()
			ui := cli.NewMockUi()
			c := cmd.GenerateResourcesCommand{UI: ui}
			if c.Run([]string{"--input", input, "--output", output}) == 0 {
				t.Fatal("accepted invalid write-only attribute")
			}
			msg := ui.ErrorWriter.String()
			if !strings.Contains(msg, `attribute "token"`) || !strings.Contains(msg, tc.reason) {
				t.Errorf("expected diagnostic identifying token and %q, got %s", tc.reason, msg)
			}
			entries, err := os.ReadDir(output)
			if err != nil {
				t.Fatal(err)
			}
			if len(entries) != 0 {
				t.Errorf("unexpected output after validation failure: %v", entries)
			}
		})
	}
}
