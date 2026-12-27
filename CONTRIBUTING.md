# How we work

1. **Start from a ticket.** If there is no ticket, write one. Agree on the acceptance criteria first.
2. **Branch from an up to date main.** Name it after the ticket: `fix/ATC-101-niner`.
3. **Write a failing test.** For a bug, the test proves you understand it.
4. **Make the smallest change that passes.** Refactoring goes in its own pull request.
5. **Run `make test`,** then commit with a message that says why.
6. **Open a pull request.** Fill in the template. Aim for under 300 changed lines.
7. **CI must pass and someone else must approve.** The author never approves their own work, and neither does the AI that wrote it.
8. **Squash and merge,** then delete the branch. Main is always releasable.

Commit messages follow Conventional Commits:

```
fix(coach): accept "niner" as the digit 9

Pilots say "niner" for nine, so runway 9 readbacks were marked wrong.

Refs: ATC-101
```

## Releases

Versions follow Semantic Versioning. Update `CHANGELOG.md`, tag main with `v0.1.1`, and push the tag.
