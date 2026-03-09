# Contributing to microfast

Thanks for your interest in contributing! Here's how to get started.

## Development Setup

```bash
git clone https://github.com/888zxc/microfast.git
cd microfast
go mod tidy
make test
```

## Making Changes

1. Fork the repo and create a feature branch from `main`
2. Write your code and add tests
3. Run the full test suite: `make test`
4. Run linters: `make lint`
5. Commit with a clear message (e.g., `feat: add /api/users endpoint`)
6. Open a Pull Request against `main`

## Code Style

- Follow standard Go conventions (`gofmt`, `go vet`)
- All exported functions must have doc comments
- Wrap errors with context: `fmt.Errorf("open config: %w", err)`
- Tests belong in `_test.go` files next to the code they test

## Commit Messages

Use [Conventional Commits](https://www.conventionalcommits.org/) format:

- `feat:` new features
- `fix:` bug fixes
- `docs:` documentation changes
- `test:` adding or updating tests
- `refactor:` code changes that don't fix bugs or add features
- `perf:` performance improvements
- `ci:` CI/CD changes

## Reporting Issues

- Use GitHub Issues
- Include Go version, OS, and steps to reproduce
- Attach relevant log output

## Code of Conduct

Be respectful and constructive. See [CODE_OF_CONDUCT.md](./CODE_OF_CONDUCT.md).
