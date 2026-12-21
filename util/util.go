package util

import (
	"errors"

	"github.com/goccy/go-json"
	"github.com/goccy/go-reflect"
)

// CopyStructValue copy identical struct value from source to dest
// will return error if source and dest is not identical
func CopyStructValue(source, dest interface{}) error {
	if reflect.ValueOf(dest).Kind() != reflect.Ptr {
		return errors.New("dest should be of pointer type")
	}
	data, err := json.Marshal(source)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dest)
}
