# Contributing

Bug reports and small pull requests are welcome.

- Open an issue with a short Go snippet that shows the problem, the output you
  got and the output you expected.
- For a fix, add a test that fails without it. Run `go vet ./...` and
  `go test -race ./...` before opening the pull request.
- Keep the API compatible with `fatih/structs`. New behaviour should be opt-in
  through a tag option, not a change to existing output.
- Standard library only; no new dependencies.
