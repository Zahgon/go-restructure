package restructure

import (
	"reflect"
)

var (
	posType = reflect.TypeOf(Pos(0))

	emptyType     = reflect.TypeOf(struct{}{})
	stringType    = reflect.TypeOf("")
	intType       = reflect.TypeOf(1)
	byteSliceType = reflect.TypeOf([]byte{})
	submatchType  = reflect.TypeOf(Submatch{})
	scalarTypes   = []reflect.Type{
		emptyType,
		stringType,
		intType,
		byteSliceType,
		submatchType,
	}
)

// determines whether t is a scalar type or a pointer to a scalar type
func isScalar(t reflect.Type) bool { _ = "STUB: not implemented"; return false }

// determines whether t is a struct type or a pointer to a struct type
func isStruct(t reflect.Type) bool { _ = "STUB: not implemented"; return false }

// ensureAlloc replaces nil pointers with newly allocated objects
func ensureAlloc(dest reflect.Value) reflect.Value {
	_ = "STUB: not implemented"
	return *new(reflect.Value)
}

// inflate the results of a match into a string
func inflateScalar(dest reflect.Value, match *match, captureIndex int, role Role) error {
	_ = "STUB: not implemented"
	return nil

	// This means the field generated a regex but we did not want the results
}

// Get the subcapture for this field

// This means the subcapture was optional and was not matched

// Get the matched bytes

// If dest is a nil pointer then allocate a new instance and assign the pointer to dest

// Deal with each recognized type

// inflate the position of a match into a Pos
func inflatePos(dest reflect.Value, match *match, captureIndex int) error {
	_ = "STUB: not implemented"
	return nil

	// This means the field generated a regex but we did not want the results
}

// Get the subcapture for this field

// This means the subcapture was optional and was not matched

// If dest is a nil pointer then allocate a new instance and assign the pointer to dest

// inflate the results of a match into a struct
func inflateStruct(dest reflect.Value, match *match, structure *Struct) error {
	_ = "STUB: not implemented"
	// Get the subcapture for this field
	return nil
}

// If the field is a nil pointer then allocate an instance and assign pointer to dest

// Inflate values into the struct fields
