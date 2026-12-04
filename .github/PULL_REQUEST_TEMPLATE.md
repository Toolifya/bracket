## Summary

<!-- What does this change and why? -->

## Type of change

- [ ] Bug fix
- [ ] New feature
- [ ] Documentation
- [ ] Refactor / internal cleanup
- [ ] Code generation or API contract change

## Checklist

- [ ] `gofmt -l .` is clean.
- [ ] `go vet ./...` passes.
- [ ] `go test ./...` passes.
- [ ] Race tests pass for affected packages.
- [ ] `go run ./cmd/bracket generate -check ./examples/hello` passes.
- [ ] Tests cover the new or changed behavior.
- [ ] `README.md` / `DESIGN.md` / `CHANGELOG.md` updated when needed.
- [ ] No third-party dependency was added.
- [ ] Generated `*_gen.go` files are committed when codegen output changes.

## Related issues

<!-- Closes #... -->
