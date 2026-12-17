package structs

import "testing"

func TestReadmeExample(t *testing.T) {
	type Server struct {
		Name   string `structs:"name"`
		Port   int    `structs:"port"`
		Secret string `structs:"-"`
	}
	m := Map(&Server{Name: "nas", Port: 8080, Secret: "x"})
	if len(m) != 2 || m["name"] != "nas" || m["port"] != 8080 {
		t.Fatalf("got %v", m)
	}
}
