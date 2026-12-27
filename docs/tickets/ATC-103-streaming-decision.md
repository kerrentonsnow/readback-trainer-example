# ATC-103: Decide whether to transcribe while the student is talking

**Type:** Decision  **Output:** an ADR, not code

Students want faster results. Today we transcribe after they stop talking.

## Answer these
- How slow is it now? Use `took_s` in the speech logs.
- What would streaming change in the browser, the API and speech?
- What gets harder to test or operate?
- What is the cheapest thing we could try first?

Write `docs/adr/0003-streaming-speech.md` in the same format as the others. "Not yet" is a valid decision if you say what would change it.
