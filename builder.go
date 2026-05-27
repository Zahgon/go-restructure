package restructure

import (
	"reflect"
	"regexp/syntax"
)

// A Role determines how a struct field is inflated
type Role int

const (
	EmptyRole Role = iota
	PosRole
	SubstructRole
	StringScalarRole
	IntScalarRole
	ByteSliceScalarRole
	SubmatchScalarRole
)

// A Struct describes how to inflate a match into a struct
type Struct struct {
	capture int
	fields  []*Field
}

// A Field describes how to inflate a match into a field
type Field struct {
	capture int     // index of the capture for this field
	index   []int   // index of this field within its parent struct
	child   *Struct // descendant struct; nil for terminals
	role    Role
}

func isExported(f reflect.StructField) bool { _ = "STUB: not implemented"; return false }

// A builder builds stencils from structs using reflection
type builder struct {
	numCaptures int
	opts        Options
}

func newBuilder(opts Options) *builder { _ = "STUB: not implemented"; return nil }

func (b *builder) nextCaptureIndex() int { _ = "STUB: not implemented"; return 0 }

func (b *builder) extractTag(tag reflect.StructTag) (string, error) {
	_ = "STUB: not implemented"
	// Allow tags that look like either `regexp:"\\w+"` or just `\w+`
	return "", nil
}

func removeCaptures(expr *syntax.Regexp) ([]*syntax.Regexp, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (b *builder) terminal(f reflect.StructField, fullName string) (*Field, *syntax.Regexp, error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

// Parse the pattern

// Remove capture nodes within the AST

// Determine the kind

func (b *builder) pos(f reflect.StructField, fullName string) (*Field, *syntax.Regexp, error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

func (b *builder) nonterminal(f reflect.StructField, fullName string) (*Field, *syntax.Regexp, error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

// nothing to do

func (b *builder) field(f reflect.StructField, fullName string) (*Field, *syntax.Regexp, error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

func (b *builder) structure(t reflect.Type) (*Struct, *syntax.Regexp, error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

// Select a capture index first so that the struct comes before its fields

// Wrap in a concat

// Wrap in a capture
