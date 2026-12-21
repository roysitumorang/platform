package util

import (
	"reflect"
	"testing"
)

type copySource struct {
	ID       int64    `json:"id"`
	Name     string   `json:"name"`
	Tags     []string `json:"tags"`
	Extra    string   `json:"extra"`
	Internal string   `json:"-"`
}

type copyDest struct {
	ID   int64    `json:"id"`
	Name string   `json:"name"`
	Tags []string `json:"tags"`
}

func TestCopyStructValue(t *testing.T) {
	src := copySource{ID: 7, Name: "acme", Tags: []string{"a"}, Extra: "ignored", Internal: "x"}
	var got copyDest
	if err := CopyStructValue(src, &got); err != nil {
		t.Fatal(err)
	}
	want := copyDest{ID: 7, Name: "acme", Tags: []string{"a"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestCopyStructValueTypeMismatch(t *testing.T) {
	var got struct {
		ID string `json:"id"`
	}
	if err := CopyStructValue(copySource{ID: 1}, &got); err == nil {
		t.Fatal("expected error for number -> string")
	}
}

func TestCopyStructValueNonPointer(t *testing.T) {
	if err := CopyStructValue(copySource{}, copyDest{}); err == nil {
		t.Fatal("expected error for non-pointer dest")
	}
}
