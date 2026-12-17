package structs

import "testing"

type benchAddr struct {
	Street string `structs:"street"`
	City   string `structs:"city"`
}

type benchUser struct {
	ID      int       `structs:"id"`
	Name    string    `structs:"name"`
	Email   string    `structs:"email,omitempty"`
	Active  bool      `structs:"active"`
	Score   float64   `structs:"score"`
	Tags    []string  `structs:"tags"`
	Addr    benchAddr `structs:"addr"`
	Others  []benchAddr
	private int //nolint:unused // must be skipped
}

func benchValue() benchUser {
	return benchUser{
		ID: 1, Name: "ada", Email: "a@x.io", Active: true, Score: 1.5,
		Tags:   []string{"a", "b"},
		Addr:   benchAddr{"1 Main", "Town"},
		Others: []benchAddr{{"2 Main", "Town"}, {"3 Main", "Town"}},
	}
}

func BenchmarkMap(b *testing.B) {
	u := benchValue()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = Map(u)
	}
}

func BenchmarkValues(b *testing.B) {
	u := benchValue()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = Values(u)
	}
}

func BenchmarkNames(b *testing.B) {
	u := benchValue()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = Names(u)
	}
}
