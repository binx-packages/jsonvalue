// The Go side of jsonvalue_bench.bx: encoding/json into `any`, with
// UseNumber so numbers keep their text as jsonvalue's do.
//
//	go test -bench . -benchtime 2s
package jsonvaluebench

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

const input = "../orders.json"

func read() []byte {
	b, _ := os.ReadFile(input)
	return b
}

func parse() any {
	d := json.NewDecoder(bytes.NewReader(read()))
	d.UseNumber()
	var v any
	d.Decode(&v)
	return v
}

func BenchmarkReadOnly(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = read()
	}
}

func BenchmarkParse(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = parse()
	}
}

func BenchmarkParseEncode(b *testing.B) {
	for i := 0; i < b.N; i++ {
		out, _ := json.Marshal(parse())
		_ = out
	}
}

func BenchmarkParsePretty(b *testing.B) {
	for i := 0; i < b.N; i++ {
		out, _ := json.MarshalIndent(parse(), "", "  ")
		_ = out
	}
}

func BenchmarkParseWalk(b *testing.B) {
	for i := 0; i < b.N; i++ {
		v := parse().(map[string]any)
		sum := int64(0)
		for _, o := range v["orders"].([]any) {
			m := o.(map[string]any)
			n, _ := m["subtotal"].(json.Number).Int64()
			sum += n
			q, _ := m["lines"].([]any)[0].(map[string]any)["qty"].(json.Number).Int64()
			sum += q
		}
		_ = sum
	}
}

func BenchmarkParseEqual(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = reflect.DeepEqual(parse(), parse())
	}
}
