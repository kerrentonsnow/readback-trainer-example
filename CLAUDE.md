# Instructions for Claude Code

Readback Trainer: five services in Docker Compose. Read `docs/architecture.md` first.

## Rules
- Never commit to main. Branch as `fix/ATC-n-topic` or `feat/ATC-n-topic`.
- For a bug, write a failing test and show it failing before you change the code.
- Keep the change as small as the ticket. Suggest other improvements; do not make them.
- Rules decide the score, never the AI model (ADR 0002). Do not change this.
- Never edit a migration that is already on main. Add a new numbered file.
- Only the API talks to the database. The browser talks only to the API.
- Never read, print or commit `.env`.
- If you change an API shape, change `contracts/openapi.yaml` and `web/src/api.ts` in the same pull request.

## Commands
- All tests: `make test`
- One service: `make test-coach`, `make test-api`, `make test-speech`, `make test-web`
- Run it: `make up`, then http://localhost:8080
