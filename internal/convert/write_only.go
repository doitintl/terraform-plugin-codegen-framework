// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package convert

// WriteOnly treats an omitted flag and an explicit false as equivalent.
type WriteOnly bool

func NewWriteOnly(flag *bool) WriteOnly {
	return WriteOnly(flag != nil && *flag)
}

func (w WriteOnly) Schema() []byte {
	if w {
		return []byte("WriteOnly: true,\n")
	}

	return nil
}
