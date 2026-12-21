package util

import (
	"reflect"
	"testing"
)

type copySource struct {
	ID       int64
	Name     string `json:"name"`
	Tags     []string
	Internal string `json:"-"`
}

type copyDest struct {
	ID   int64    `json:"id"`
	Name string   `json:"NAME"`
	Tags []string `json:"tags"`
}

func TestCopyStructValue(t *testing.T) {
	src := copySource{ID: 7, Name: "acme", Internal: "x"}
	var got copyDest
	if err := CopyStructValue(src, &got); err != nil {
		t.Fatal(err)
	}
	want := copyDest{ID: 7, Name: "acme"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	if got.Tags != nil {
		t.Fatalf("nil slice should stay nil, got %#v", got.Tags)
	}
}

func TestCopyStructValueNonPointer(t *testing.T) {
	if err := CopyStructValue(copySource{}, copyDest{}); err == nil {
		t.Fatal("expected error for non-pointer dest")
	}
}
