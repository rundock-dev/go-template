<!--
Thanks for contributing! Please fill in the sections below so reviewers have the
context they need. Keep the PR focused — one logical change per pull request.
-->

## Summary

<!-- What does this change do, and why? Describe the behaviour before and after. -->

## Type of change

<!-- Tick all that apply. -->

- [ ] Bug fix (non-breaking change that fixes an issue)
- [ ] New feature (non-breaking change that adds capability)
- [ ] Breaking change (fix or feature that changes existing behaviour)
- [ ] Refactor / internal change (no user-facing behaviour change)
- [ ] Documentation
- [ ] CI / build / tooling

## Checklist

- [ ] Tests added or updated for the change
- [ ] `go test -race ./...` passes locally
- [ ] `go vet ./...` passes and `golangci-lint` is clean
- [ ] Documentation updated where behaviour or configuration changed
- [ ] No forbidden patterns introduced (no global state, service locator, or DI framework)
- [ ] Follows the project layering (dependencies constructed explicitly and passed down: config → logger → metrics → database → redis → repositories → services → http → workers)
- [ ] Commits are scoped and messages are meaningful

## Linked issues

<!-- Use "Closes #123" / "Fixes #123" so the issue closes automatically on merge. -->

Closes #

## Notes for reviewers

<!-- Anything reviewers should focus on, trade-offs made, or follow-ups planned. -->
