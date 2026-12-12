package marketDataScraper

import (
	"reflect"
	"testing"
)

func TestDecodeSvelteNodes(t *testing.T) {
	// Node 1 is a devalue array: every field and element is an index into it, with -1 for
	// undefined, plus a tagged Date and a string referenced twice.
	body := []byte(`{"type":"data","nodes":[
		{"type":"skip"},
		{"type":"data","data":[
			{"title":1,"rows":2,"missing":-1,"when":5},
			"Shell",
			[3,4],
			[7,1],
			[8,6],
			["Date","2026-12-11T00:00:00.000Z"],
			"BP p.l.c.",
			"SHEL",
			"BP"
		]}
	]}`)

	nodes, err := decodeSvelteNodes(body)
	if err != nil {
		t.Fatal(err)
	}
	if nodes[0] != nil {
		t.Errorf("a node without data should decode to nil, got %v", nodes[0])
	}
	page, err := svelteNode(nodes, 1)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]interface{}{
		"title":   "Shell",
		"rows":    []interface{}{[]interface{}{"SHEL", "Shell"}, []interface{}{"BP", "BP p.l.c."}},
		"missing": nil,
		"when":    "2026-12-11T00:00:00.000Z",
	}
	if !reflect.DeepEqual(page, want) {
		t.Errorf("got %#v\nwant %#v", page, want)
	}

	if _, err := svelteNode(nodes, 5); err == nil {
		t.Error("expected an error for a missing node, not a panic")
	}
}
