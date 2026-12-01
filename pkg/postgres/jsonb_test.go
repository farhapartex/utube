package postgres

import (
	"reflect"
	"testing"
)

type sample struct {
	Title string   `json:"title"`
	Tags  []string `json:"tags"`
}

func TestJSONRoundTrip(t *testing.T) {
	in := sample{Title: "Hello", Tags: []string{"go", "video"}}

	v, err := JSONValue(in)
	if err != nil {
		t.Fatalf("JSONValue: %v", err)
	}

	// drivers return jsonb as []byte or string depending on the protocol
	for _, src := range []any{v, string(v.([]byte))} {
		var out sample
		if err := ScanJSON(src, &out); err != nil {
			t.Fatalf("ScanJSON(%T): %v", src, err)
		}
		if !reflect.DeepEqual(in, out) {
			t.Errorf("round trip from %T = %+v, want %+v", src, out, in)
		}
	}
}

func TestScanJSONHandlesNullAndRejectsOtherTypes(t *testing.T) {
	out := sample{Title: "unchanged"}
	if err := ScanJSON(nil, &out); err != nil || out.Title != "unchanged" {
		t.Errorf("NULL must leave the value untouched, got %+v, err %v", out, err)
	}
	if err := ScanJSON(42, &out); err == nil {
		t.Error("an int must not scan into jsonb")
	}
	if err := ScanJSON([]byte("{not json"), &out); err == nil {
		t.Error("invalid json must fail")
	}
}
