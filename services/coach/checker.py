"""Deterministic readback checker.

The score must be repeatable and explainable, so plain rules decide it.
The AI model only writes the coaching text. See docs/adr/0002.
"""

import re
from difflib import get_close_matches

DIGITS = {
    "zero": "0", "oh": "0", "one": "1", "two": "2", "three": "3", "tree": "3",
    "four": "4", "fower": "4", "five": "5", "fife": "5", "six": "6",
    "seven": "7", "eight": "8", "nine": "9",
}  # fmt: skip
LETTERS = dict(
    zip(
        "abcdefghijklmnopqrstuvwxyz",
        "alpha bravo charlie delta echo foxtrot golf hotel india juliett kilo lima mike "
        "november oscar papa quebec romeo sierra tango uniform victor whiskey xray yankee "
        "zulu".split(),
        strict=True,
    )
)
# General speech models often run call sign letters together: "Elphabravo".
LETTER_PAIRS = {a + b: [a, b] for a in LETTERS.values() for b in LETTERS.values()}
SPELLINGS = {"alfa": "alpha", "alf": "alpha", "juliet": "juliett", "whisky": "whiskey"}
IGNORED = {"of", "the", "and", "to", "uh", "um"}


def normalize(text: str) -> list[str]:
    """Reduce different spellings of the same call to one list of tokens.

    "Runway 27L" and "runway two seven left" both become: runway 2 7 left
    """
    text = text.lower().replace("x-ray", "xray")
    text = re.sub(r"(?<=\d),(?=\d{3})", "", text)  # 5,000 becomes 5000
    text = re.sub(r"(runway \d{1,2}) ?([lrc])\b", _runway_side, text)
    out: list[str] = []
    for word in re.findall(r"\d+|[a-z]+", re.sub(r"(?<=\d)\.(?=\d)", " point ", text)):
        if word in IGNORED:
            continue
        if word in ("thousand", "hundred"):
            _apply_multiplier(out, word)
        elif word.isdigit():
            out.extend(word)
        elif word in DIGITS:
            out.append(DIGITS[word])
        elif len(word) <= 2 and out and out[-1] in {*"0123456789", *LETTERS.values()}:
            out.extend(LETTERS[c] for c in word)  # the AB in 345AB
        elif out and out[-1].isdigit() and (pair := _glued_letters(word)):
            out.extend(pair)
        else:
            out.append(SPELLINGS.get(word, word))
    return out


def _glued_letters(word: str) -> list[str]:
    """Split "alfabravo" into alpha, bravo. Used only right after a digit, where we
    expect call sign letters, so it cannot rewrite ordinary words."""
    match = get_close_matches(word, LETTER_PAIRS, n=1, cutoff=0.8)
    return LETTER_PAIRS[match[0]] if match else []


def _runway_side(m: re.Match) -> str:
    return f"{m[1]} { {'l': 'left', 'r': 'right', 'c': 'center'}[m[2]] }"


def _apply_multiplier(out: list[str], word: str) -> None:
    """five thousand becomes 5 0 0 0, and three thousand five hundred becomes 3 5 0 0."""
    if word == "thousand":
        out.extend("000")
    elif len(out) >= 4 and out[-4:-1] == ["0", "0", "0"]:
        out[-4:] = [out[-1], "0", "0"]
    else:
        out.extend("00")


def contains(tokens: list[str], phrase: list[str]) -> bool:
    n = len(phrase)
    return any(tokens[i : i + n] == phrase for i in range(len(tokens) - n + 1))


def check(transcript: str, elements: list[dict]) -> dict:
    tokens = normalize(transcript)
    results = [
        {
            "label": e["label"],
            "critical": e["critical"],
            "ok": any(contains(tokens, normalize(a)) for a in e["accept"]),
        }
        for e in elements
    ]
    return {
        "passed": all(r["ok"] for r in results if r["critical"]),
        "score": round(100 * sum(r["ok"] for r in results) / len(results)),
        "results": results,
    }
