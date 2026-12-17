# structs

[![Go Reference](https://pkg.go.dev/badge/github.com/Saransh-Jainbu/structs.svg)](https://pkg.go.dev/github.com/Saransh-Jainbu/structs)
[![ci](https://github.com/Saransh-Jainbu/structs/actions/workflows/ci.yml/badge.svg)](https://github.com/Saransh-Jainbu/structs/actions/workflows/ci.yml)

Convert a Go struct to a `map[string]any`, list its field names and values, and
read or set fields by name. A maintained, faster fork of the archived
`github.com/fatih/structs`.

Maintained, drop-in continuation of [fatih/structs](https://github.com/fatih/structs),
the small package that turns Go structs into `map[string]any` and gives
field-level helpers. The original was archived in 2018; this keeps it working on
current Go.

```bash
go get github.com/Saransh-Jainbu/structs
```

To migrate, change the import path. The API and the `structs:"..."` tags are
unchanged.

```go
type Server struct {
    Name    string `structs:"name"`
    Port    int    `structs:"port"`
    Secret  string `structs:"-"`
}

m := structs.Map(&Server{Name: "nas", Port: 8080, Secret: "x"})
// map[name:nas port:8080]
```

Helpers: `Map`, `FillMap`, `Values`, `Fields`, `Names`, `IsZero`, `HasZero`,
`Name`, `IsStruct`, and the `Struct`/`Field` types for field-level access.
Tag options: `omitempty`, `omitnested`, `flatten`, `string`.

## Migrating from fatih/structs

Change the import path; nothing else needs to change.

```bash
# in your module: rewrite imports, then fetch the new dependency
grep -rl --include='*.go' 'github.com/fatih/structs' . \
  | xargs sed -i 's#github.com/fatih/structs#github.com/Saransh-Jainbu/structs#g'
go get github.com/Saransh-Jainbu/structs@latest && go mod tidy
```

On macOS use `sed -i ''`. Check with `git diff` and run your tests.

## What changed from upstream

Bug fixes (each has a regression test; the upstream issue is in brackets):

- `Map` and `Values` no longer overflow the stack on a pointer cycle such as
  `n.Child = n`; the repeated pointer is kept as it is ([#107]).
- `flatten` combined with `omitempty` no longer panics when every field of the
  flattened struct is empty, and `flatten` on a `map[string]int` no longer
  panics ([#95]).
- `Values` keeps `time.Time` and other structs without exported fields instead
  of dropping them ([#114]).
- `Values` honours a custom `TagName` for nested structs ([#28]).

Speed: field lists and parsed tags are cached per type, and fields are read by
index instead of by name. On a struct with nested values and slices:

| | upstream | this module |
|---|---|---|
| `Map` | 4.6 µs, 39 allocs | 2.0 µs, 20 allocs |
| `Values` | 2.9 µs, 24 allocs | 1.1 µs, 11 allocs |

(`go test -bench .`, Go 1.27, one machine; run it yourself.)

Housekeeping: Go modules, CI on Go 1.21 and the current release, `any` and
`reflect.Pointer`, lint-clean, 100% statement coverage.

[#107]: https://github.com/fatih/structs/issues/107
[#95]: https://github.com/fatih/structs/issues/95
[#114]: https://github.com/fatih/structs/issues/114
[#28]: https://github.com/fatih/structs/issues/28

Upstream commit this started from: `878a968`.

## Licence

MIT. Original work © Fatih Arslan; see [LICENSE](LICENSE).
