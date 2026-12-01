package aoc

import (
	"reflect"
	"testing"
)

func TestInts(t *testing.T) {
	got := Ints("p=3,-4 v=10 x12y")
	want := []int{3, -4, 10, 12}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Ints = %v, want %v", got, want)
	}
}

func TestGrid(t *testing.T) {
	g := ParseGrid("ab\ncS")
	if g.W != 2 || g.H != 2 {
		t.Fatalf("size = %dx%d", g.W, g.H)
	}
	p, ok := g.Find('S')
	if !ok || p != (P{1, 1}) {
		t.Fatalf("Find = %v %v", p, ok)
	}
	if g.In(P{2, 0}) {
		t.Fatal("expected out of bounds")
	}
}
