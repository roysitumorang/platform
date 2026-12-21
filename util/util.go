package util

import (
	"encoding/json/v2"
	"errors"
	"reflect"
)

// CopyStructValue copy identical struct value from source to dest
// will return error if source and dest is not identical
func CopyStructValue(source, dest any) error {
	if reflect.ValueOf(dest).Kind() != reflect.Pointer {
		return errors.New("dest should be of pointer type")
	}
	data, err := json.Marshal(source)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dest)
}
