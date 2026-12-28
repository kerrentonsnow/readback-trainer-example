# Readback Trainer

A small, complete example of a modern software product. You hear an ATC clearance, read it back by voice, and get scored.

It is a teaching example with a fictional aircraft. It is not for operational use or real flight training.

## Run it on a Mac

You need Docker Desktop and Git. Nothing else.

```
cp .env.example .env
make up
```

Then open http://localhost:8080. The first build downloads about 280 MB of speech models plus the base images. Later starts take seconds. Your browser asks for the microphone the first time you record.

| Command | What it does |
|---|---|
| `make up` | Build and start everything |
| `make logs` | Follow logs from every service |
| `make test` | Run every test, inside containers |
| `make db` | Open a SQL prompt |
| `make down` | Stop everything and keep the data |

AI coaching text is optional. Put an Anthropic API key in `.env` and run `make up` again. Without a key, the coach uses fixed text.

## What is inside

| Folder | Language | Job |
|---|---|---|
| `web` | TypeScript | Browser interface and recording |
| `services/api` | Go | Owns the data and coordinates the others |
| `services/speech` | Python | Speech to text and text to speech, run locally |
| `services/coach` | Python | Scores with rules, then adds coaching text |
| `services/api/migrations` | SQL | Database structure and scenarios |

Start with [the architecture](docs/architecture.md), then the [decision records](docs/adr).

## Practice on it

`docs/tickets` holds three tickets. ATC-101 is a real bug left in on purpose: the takeoff scenario marks "runway niner" as wrong. See [CONTRIBUTING.md](CONTRIBUTING.md) for the workflow.

This is a test change.