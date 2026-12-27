# ADR 0002: Rules decide the score, AI explains it

Status: accepted

## Context
A language model could grade the readback directly. It could also give two answers to the same recording, and it can be talked into a better grade.

## Decision
Plain rules decide pass, fail and score. The model writes only the coaching text, and gets the final result as input.

## Consequences
- Scores are repeatable, testable and explainable to an instructor.
- The app works without an API key and during an AI outage.
- Rules need work for each new kind of clearance.
- Coaching text can still be wrong, so the screen labels it as AI.
