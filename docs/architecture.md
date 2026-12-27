# Architecture

```mermaid
flowchart LR
  B[Browser] --> W[web<br/>nginx + TypeScript]
  W --> A[api<br/>Go]
  A --> S[speech<br/>Python]
  A --> C[coach<br/>Python]
  A --> D[(PostgreSQL)]
  C -. optional .-> M[Claude API]
```

## One readback, step by step

1. The browser records, converts to 16 kHz mono WAV and posts it to the API.
2. The API loads the scenario from PostgreSQL.
3. The API sends the audio to speech and gets a transcript.
4. The API sends the transcript and the required elements to coach.
5. Coach scores with rules, then asks Claude for coaching text, or uses fixed text.
6. The API saves the attempt and returns the result.

The API gives each request an ID. It appears in the logs of all three services and in the `X-Request-ID` response header.

## Boundaries

| Service | Knows about | Must not know about |
|---|---|---|
| web | Screens and recording | Database, speech engine, scoring rules |
| api | Scenarios, attempts, order of steps | How speech works, phraseology rules |
| speech | Audio | ATC, users, database |
| coach | Phraseology | Audio, database |

## When something fails

| Failure | What the user sees |
|---|---|
| Claude is down or slow | Fixed coaching text. The score is unaffected. |
| speech is down | "Speech service unavailable". Typed readbacks still work. |
| Database is down | The API reports unhealthy and requests fail with a clear message. |

## Known limits
- No login. It listens only on your own machine. Add authentication before sharing it.
- Speech is processed after you stop talking, not while you talk.
- Scoring looks for required phrases. It does not notice extra, wrong ones.
- A general speech model can mishear ATC terms, such as "heading two four zero" as "heading to 4 0".
