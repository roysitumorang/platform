package util

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"reflect"
)

// copyOptions make CopyStructValue match the encoding/json v1 behaviour it
// has always relied on when copying between structs (e.g. models into
// protobuf messages) that only share JSON field names.
var copyOptions = json.JoinOptions(
	json.FormatNilSliceAsNull(true),
	json.FormatNilMapAsNull(true),
	json.MatchCaseInsensitiveNames(true),
	jsontext.AllowDuplicateNames(true),
	jsontext.AllowInvalidUTF8(true),
)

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
