package ids

import (
	"reflect"
	"testing"
)

func TestNormalizeAlreadyCanonical(t *testing.T) {
	want := []string{"alpha", "beta"}
	if got := Normalize([]string{"alpha", "beta", "alpha", ""}); !reflect.DeepEqual(got, want) {
		t.Fatalf("Normalize() = %q, want %q", got, want)
	}
}
