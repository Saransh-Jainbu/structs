# structs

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

## What changed from upstream

- Module path, Go modules, and CI on Go 1.21 and the current release.
- `interface{}` is now `any`; `reflect.Ptr` is now `reflect.Pointer`.
- Lint-clean (`go vet`, golangci-lint); 100% statement coverage kept.

Upstream commit this started from: `878a968`.

## Licence

MIT. Original work © Fatih Arslan; see [LICENSE](LICENSE).
