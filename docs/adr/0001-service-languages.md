# ADR 0001: Go, Python and TypeScript

Status: accepted

## Context
We need a browser interface, a network service, speech models and an AI client. Every extra language adds tools, updates and hiring needs.

## Decision
- **TypeScript** for the browser. It is the browser's own ecosystem, and types catch mistakes early.
- **Python** for speech and coaching. Speech and AI libraries appear there first.
- **Go** for the API. It handles many connections cheaply and ships as one small file.

## Alternatives
- **Python for the API too.** One language fewer. This is the better choice for a team of one or two, and a fair challenge to this decision.
- **Rust or C++ for speech.** The heavy work already runs in C++ inside the library. Rewriting our thin wrapper gains nothing.
- **C# for the API.** Equally capable. Right if the team already knows .NET.

## Consequences
Three toolchains to keep updated. Containers hide them from people who only want to run the app.
