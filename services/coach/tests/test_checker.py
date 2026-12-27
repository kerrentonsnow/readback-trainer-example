"""Known readbacks with known answers. Every bug we fix adds a row here."""

import pytest

from checker import check, normalize


@pytest.mark.parametrize(
    "said,expected",
    [
        ("Runway 27L", "runway 2 7 left"),
        ("runway two seven left", "runway 2 7 left"),
        ("climb and maintain 5,000", "climb maintain 5 0 0 0"),
        ("five thousand", "5 0 0 0"),
        ("three thousand five hundred", "3 5 0 0"),
        ("one zero thousand", "1 0 0 0 0"),
        ("Cessna 345AB", "cessna 3 4 5 alpha bravo"),
        ("Cessna 3-4-5 Alfa Bravo", "cessna 3 4 5 alpha bravo"),
        ("Sessna 345, Elphabravo", "sessna 3 4 5 alpha bravo"),
        ("SESNA 345-ALF-BRAVO", "sesna 3 4 5 alpha bravo"),
        ("3000 descending", "3 0 0 0 descending"),
        ("one two one point five", "1 2 1 point 5"),
        ("121.5", "1 2 1 point 5"),
    ],
)
def test_normalize(said, expected):
    assert normalize(said) == expected.split()


TAXI = [
    {"label": "Runway", "accept": ["runway 27"], "critical": True},
    {"label": "Hold short", "accept": ["holding short runway 33 left"], "critical": True},
    {"label": "Route", "accept": ["via alpha"], "critical": False},
]


@pytest.mark.parametrize(
    "said,passed,score",
    [
        ("runway 27 via alpha, holding short of runway 33 left", True, 100),
        ("runway 27, holding short of runway 33 left", True, 67),
        ("runway 27 via alpha, holding short of runway 33 right", False, 67),
        ("roger", False, 0),
    ],
)
def test_check(said, passed, score):
    result = check(said, TAXI)
    assert (result["passed"], result["score"]) == (passed, score)
