package util

import (
	jsonv1 "encoding/json"
	"encoding/json/v2"
	"errors"
	"reflect"
)

// copyOptions gives encoding/json/v2 the encoding/json v1 semantics
// (case-insensitive names, legacy omitempty, nil slices/maps as null,
// time.Duration as a number, ...) that CopyStructValue has always relied
// on when copying between structs that only share JSON field names.
var copyOptions = jsonv1.DefaultOptionsV1()

// CopyStructValue copy identical struct value from source to dest
// will return error if source and dest is not identical
func CopyStructValue(source, dest any) error {
	if reflect.ValueOf(dest).Kind() != reflect.Pointer {
		return errors.New("dest should be of pointer type")
	}
	data, err := json.Marshal(source, copyOptions)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dest, copyOptions)
}
