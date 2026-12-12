package marketDataScraper

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
)

func fetchData(url string) ([]byte, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch data: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %v", err)
	}

	return data, nil
}

// stockanalysis.com serves its pages' data as SvelteKit __data.json payloads.
// Each node's data is a flat array (the "devalue" format) in which every
// object field and array element is an index into that same array. Indexing it
// by hand with unchecked type assertions panics whenever upstream adds,
// removes or reorders a field, so every scraper decodes it here instead and
// reads plain nested maps.

// Negative indices are devalue's encodings of values JSON cannot hold.
const (
	devalueUndefined = -1
	devalueHole      = -2
	devalueNaN       = -3
	devaluePosInf    = -4
	devalueNegInf    = -5
	devalueNegZero   = -6
)

type sveltePayload struct {
	Type  string `json:"type"`
	Nodes []struct {
		Type string          `json:"type"`
		Data json.RawMessage `json:"data"`
	} `json:"nodes"`
}

// fetchSvelteNodes fetches a __data.json URL and returns the decoded root
// value of each node. A node that carries no data decodes to nil.
func fetchSvelteNodes(url string) ([]interface{}, error) {
	body, err := fetchData(url)
	if err != nil {
		return nil, err
	}
	return decodeSvelteNodes(body)
}

func decodeSvelteNodes(body []byte) ([]interface{}, error) {
	var payload sveltePayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("failed to parse SvelteKit payload: %w", err)
	}
	if payload.Type != "data" {
		return nil, fmt.Errorf("unexpected SvelteKit payload type %q", payload.Type)
	}

	nodes := make([]interface{}, len(payload.Nodes))
	for i, node := range payload.Nodes {
		if node.Type != "data" || len(node.Data) == 0 {
			continue
		}
		var flat []interface{}
		if err := json.Unmarshal(node.Data, &flat); err != nil {
			return nil, fmt.Errorf("failed to parse node %d: %w", i, err)
		}
		if len(flat) == 0 {
			continue
		}
		nodes[i] = newDevalueDecoder(flat).decode(0)
	}
	return nodes, nil
}

// svelteNode returns node i of a decoded payload as a map, or an error naming
// what was expected, so a layout change surfaces as an error and not a panic.
func svelteNode(nodes []interface{}, i int) (map[string]interface{}, error) {
	if i >= len(nodes) {
		return nil, fmt.Errorf("unexpected payload: want at least %d nodes, got %d", i+1, len(nodes))
	}
	node, ok := nodes[i].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected payload: node %d is not an object", i)
	}
	return node, nil
}

type devalueDecoder struct {
	flat     []interface{}
	done     map[int]interface{}
	visiting map[int]bool
}

func newDevalueDecoder(flat []interface{}) *devalueDecoder {
	return &devalueDecoder{flat: flat, done: map[int]interface{}{}, visiting: map[int]bool{}}
}

func (d *devalueDecoder) decode(index int) interface{} {
	switch index {
	case devalueUndefined, devalueHole:
		return nil
	case devalueNaN:
		return math.NaN()
	case devaluePosInf:
		return math.Inf(1)
	case devalueNegInf:
		return math.Inf(-1)
	case devalueNegZero:
		return 0.0
	}
	if index < 0 || index >= len(d.flat) {
		return nil
	}
	if v, ok := d.done[index]; ok {
		return v
	}
	// The format permits cycles; stockanalysis payloads have none, but a cycle
	// must not recurse forever.
	if d.visiting[index] {
		return nil
	}
	d.visiting[index] = true
	defer delete(d.visiting, index)

	var out interface{}
	switch v := d.flat[index].(type) {
	case map[string]interface{}:
		m := make(map[string]interface{}, len(v))
		for k, ref := range v {
			m[k] = d.decodeRef(ref)
		}
		out = m
	case []interface{}:
		// Typed values (Date, Set, Map, ...) are tagged arrays whose first
		// element is the type name. Dates are the only kind these pages use;
		// keep their ISO string.
		if len(v) == 2 {
			if tag, ok := v[0].(string); ok && tag == "Date" {
				out = v[1]
				break
			}
		}
		s := make([]interface{}, len(v))
		for i, ref := range v {
			s[i] = d.decodeRef(ref)
		}
		out = s
	default:
		out = v
	}
	d.done[index] = out
	return out
}

func (d *devalueDecoder) decodeRef(ref interface{}) interface{} {
	f, ok := ref.(float64)
	if !ok {
		return nil
	}
	return d.decode(int(f))
}

// Accessors for decoded values. Each returns the zero value when the field is
// absent or of another type.

func mapField(m map[string]interface{}, key string) map[string]interface{} {
	v, _ := m[key].(map[string]interface{})
	return v
}

func sliceField(m map[string]interface{}, key string) []interface{} {
	v, _ := m[key].([]interface{})
	return v
}

func stringField(m map[string]interface{}, key string) string {
	v, _ := m[key].(string)
	return v
}

func floatField(m map[string]interface{}, key string) (float64, bool) {
	v, ok := m[key].(float64)
	return v, ok
}
