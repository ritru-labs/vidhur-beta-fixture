package ids

import (
	"reflect"
	"testing"
)

func TestNormalizeIgnoresSurroundingWhitespace(t *testing.T) {
	input := []string{"  alpha ", "beta", "alpha", "\t", " beta\n", "gamma"}
	before := append([]string(nil), input...)
	want := []string{"alpha", "beta", "gamma"}
	if got := Normalize(input); !reflect.DeepEqual(got, want) {
		t.Fatalf("Normalize() = %q, want %q", got, want)
	}
	if !reflect.DeepEqual(input, before) {
		t.Fatal("Normalize changed its input")
	}
}
