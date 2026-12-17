package structs

import (
	"reflect"
	"testing"
	"time"
)

// Upstream fatih/structs#95: flatten together with omitempty panicked when
// every field of the flattened struct was empty.
func TestFlattenAllEmpty(t *testing.T) {
	type In struct {
		A string `structs:"a,omitempty"`
		B string `structs:"b,omitempty"`
	}
	type Out struct {
		In `structs:",flatten"`
		C  string
	}
	got := Map(Out{})
	want := map[string]any{"C": ""}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

// Upstream #107: a pointer cycle overflowed the stack.
func TestMapPointerCycle(t *testing.T) {
	type Node struct {
		Child *Node
		Log   string
	}
	n := &Node{Log: "x"}
	n.Child = n

	got := Map(n)
	if got["Log"] != "x" {
		t.Fatalf("Log = %v", got["Log"])
	}
	if got["Child"] != n {
		t.Fatalf("Child should be kept as the pointer, got %#v", got["Child"])
	}
}

func TestMapPointerCycleIndirect(t *testing.T) {
	type A struct{ Items []*A }
	a := &A{}
	a.Items = []*A{a}
	if got := Map(a); got["Items"] == nil {
		t.Fatalf("got %#v", got)
	}
}

// A struct shared in two places is not a cycle and is converted both times.
func TestMapSharedPointerIsNotCycle(t *testing.T) {
	type Leaf struct{ V int }
	type Root struct{ A, B *Leaf }
	l := &Leaf{V: 1}
	got := Map(Root{A: l, B: l})
	for _, k := range []string{"A", "B"} {
		if m, ok := got[k].(map[string]any); !ok || m["V"] != 1 {
			t.Fatalf("%s = %#v", k, got[k])
		}
	}
}

func TestValuesPointerCycle(t *testing.T) {
	type Node struct {
		Child *Node
		N     int
	}
	n := &Node{N: 7}
	n.Child = n
	got := Values(n)
	if len(got) != 2 || got[0] != n || got[1] != 7 {
		t.Fatalf("got %#v", got)
	}
}

// Upstream #114: Values dropped a time.Time field.
func TestValuesKeepsTime(t *testing.T) {
	type T struct {
		Name string
		At   time.Time
	}
	at := time.Unix(1, 0)
	got := Values(T{Name: "n", At: at})
	if len(got) != 2 || got[0] != "n" || !got[1].(time.Time).Equal(at) {
		t.Fatalf("got %#v", got)
	}
}

// Upstream #28: Values ignored a custom tag name for nested structs.
func TestValuesCustomTagNested(t *testing.T) {
	type In struct {
		X int `custom:"-"`
		Y int
	}
	type Out struct{ In In }
	s := New(Out{In: In{X: 1, Y: 2}})
	s.TagName = "custom"
	got := s.Values()
	if len(got) != 1 || got[0] != 2 {
		t.Fatalf("got %#v", got)
	}
}

// flatten on a map that is not map[string]any used to panic; it now keeps the
// field under its name.
func TestFlattenPlainMap(t *testing.T) {
	type S struct {
		M map[string]int `structs:",flatten"`
	}
	got := Map(S{M: map[string]int{"a": 1}})
	if !reflect.DeepEqual(got["M"], map[string]int{"a": 1}) {
		t.Fatalf("got %#v", got)
	}
}

func TestFlattenPointerToMap(t *testing.T) {
	type S struct {
		M *map[string]int `structs:",flatten"`
	}
	m := map[string]int{"a": 1}
	got := Map(S{M: &m})
	if len(got) != 1 {
		t.Fatalf("got %#v", got)
	}
}
