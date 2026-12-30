/*
SPDX-FileCopyrightText: 2026 Andrey Chernykh
SPDX-License-Identifier: MIT
*/

// Package model defines the foundational value types shared across all layers
// of the tgen pipeline: Name, Reference, Key, Position, and their companions.
package model

import "time"

// Name is the name of an API definition before language-specific formatting.
type Name string

// Reference identifies a definition or release by its documentation anchor.
type Reference string

// DefinitionKind classifies what a reference names, telling a target which
// shape to render it as. It is not the kind of a documentation heading:
// a heading may announce nothing recognizable, which no definition is,
// and no heading announces an alias, which tgen introduces on its own.
type DefinitionKind string

// The pipeline distinguishes four kinds of definitions.
const (
	DefinitionKindObject DefinitionKind = "object"
	DefinitionKindMethod DefinitionKind = "method"
	DefinitionKindUnion  DefinitionKind = "union"
	DefinitionKindAlias  DefinitionKind = "alias"
)

// FileKind classifies what a reference has to do with a file, telling a target
// whether the value hands its file over itself or asks what it holds to hand
// over theirs. A reference classified by nothing reaches no file at all,
// which is most of them, so the kind is carried only where it applies.
type FileKind string

const (
	// FileKindFile marks the type a file is sent as, which is one definition
	// and no other.
	FileKindFile FileKind = "file"
	// FileKindCarrier marks a definition holding a file somewhere inside,
	// however deep.
	FileKindCarrier FileKind = "carrier"
)

// Direction is where a definition travels between a client and the API,
// telling a target whether the value has to write itself into a request,
// read itself out of a response, or answer for both. It classifies what is
// carried and not what carries it: a method is an operation rather than cargo,
// and what travels is the parameters it takes and the value it hands back.
type Direction string

const (
	// DirectionOutbound marks a definition only a request carries, which
	// writes itself and is never read back.
	DirectionOutbound Direction = "outbound"
	// DirectionInbound marks a definition only a response carries, which is
	// read and never written.
	DirectionInbound Direction = "inbound"
	// DirectionBidirectional marks a definition a request and a response both
	// carry, which does either.
	DirectionBidirectional Direction = "bidirectional"
)

// Optionality is true when a field or parameter may be omitted.
type Optionality bool

// Key is the API name of an object field or method parameter.
type Key string

// Position is where a record's source put it: a field among the rows of its
// owner's table, a definition among the headings of the page. It is assigned
// once, when the record is read, and never recomputed, so a table that drops
// records keeps the gaps their positions leave behind. Which positions a given
// table admits is stated by that table.
type Position int

// DiscriminatorValue is the fixed field value that identifies a union variant.
type DiscriminatorValue string

// ReleaseVersion is the version number of a Telegram Bot API release.
type ReleaseVersion string

// ReleaseDate is the publication date of a Telegram Bot API release.
type ReleaseDate time.Time

// FieldKey identifies a field or parameter within the object or method that
// owns it, pairing the owner's reference with the field's own key.
type FieldKey struct {
	Owner Reference
	Key   Key
}

// VariantKey identifies a variant within the union that owns it, pairing the
// owner's reference with the variant's own reference.
type VariantKey struct {
	Owner Reference
	Ref   Reference
}

// Description provides access to the text and links of an API description.
type Description interface {
	// Value returns the description text.
	Value() (string, error)
	// Links returns the links in the description.
	Links() ([]string, error)
}
