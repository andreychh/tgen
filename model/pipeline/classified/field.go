/*
SPDX-FileCopyrightText: 2026 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

package classified

import (
	"github.com/andreychh/tgen/model"
	"github.com/andreychh/tgen/model/pipeline/parsed"
)

// Field is a classified field, an alias of [parsed.Field]: the classified
// stage changes which fields belong to Fields, not the shape of any single
// field.
type Field = parsed.Field

// FieldFilter is a [pipeline.Filter] that excludes a field already extracted
// into discriminators.
type FieldFilter struct {
	discriminators Discriminators
}

// NewFieldFilter constructs a FieldFilter over the discriminators already
// extracted from Fields.
func NewFieldFilter(discriminators Discriminators) FieldFilter {
	return FieldFilter{discriminators: discriminators}
}

// Apply implements [pipeline.Filter]. It excludes the field identified by key
// when it serves as its owner's discriminator.
func (f FieldFilter) Apply(key model.FieldKey, _ Field) bool {
	record, exists := f.discriminators.Lookup(key.Owner)
	return !exists || record.Key != key.Key
}
