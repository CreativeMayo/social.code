"""Read social.code. Python 3.10+, standard library only.

The rules (rule, when, then, @scale, @layer, @group) are Social Code v0, as
written down in sources/social-code-v0.md. Three lines are proposed additions,
so that projects can stand on each other:

    project shared-tools revision 2              which project this is
    axiom reply from right-of-reply revision 2   what it takes from another one
    means affected owner borrower                a word it has settled

An axiom can also be stated in place, as axiom reply "A person affected ...",
and a word can be taken from an axiom, as means stranger from strangers.
"""
from dataclasses import dataclass, field
import re

NAME = r"[a-z][a-z0-9_]*"
PROJECT = r"[a-z0-9][a-z0-9_-]*"
DOTTED = r"[A-Za-z_][A-Za-z0-9_]*(?:\.[A-Za-z_][A-Za-z0-9_]*)*"
TOKEN = re.compile(rf'\s*(?:"([^"]*)"|(-?[0-9]+(?:\.[0-9]+)?)(?![\w.])|({DOTTED})(?![\w.]))')
SCALES = ("ss0", "ss1", "ss2", "ss3", "ss4")
LAYERS = ("unconscious", "conscious", "public")


class SocialCodeError(ValueError):
    """Says what is wrong and on which line, counting from 1."""


class Word(str):
    """A bare word. In a when it catches a value. In a then it stands for one."""


@dataclass
class Call:
    target: str
    args: tuple
    line: int


@dataclass
class Rule:
    name: str
    line: int
    whens: list = field(default_factory=list)
    thens: list = field(default_factory=list)
    scale: str = "ss0"
    layer: str = "conscious"
    groups: list = field(default_factory=list)


@dataclass
class Axiom:
    name: str
    line: int
    text: str | None = None      # stated here
    project: str | None = None   # or taken from another project
    revision: int | None = None


@dataclass
class Reading:
    """One revision of one project's social.code."""
    project: str | None = None
    revision: int | None = None
    forked_from: tuple | None = None
    axioms: dict = field(default_factory=dict)
    means: dict = field(default_factory=dict)
    rules: dict = field(default_factory=dict)

    @property
    def links(self):
        return [a for a in self.axioms.values() if a.project]


def parse(text):
    reading, rule = Reading(), None
    for number, raw in enumerate(text.splitlines(), 1):
        line = raw.strip()
        if not line or line.startswith("#"):
            continue
        if raw[0] in " \t":
            if rule is None:
                raise SocialCodeError(f"line {number}: this clause has no rule above it")
            _clause(rule, line, number)
        else:
            rule = _header(reading, line, number)
    for rule in reading.rules.values():
        if not rule.whens or not rule.thens:
            raise SocialCodeError(f"line {rule.line}: {rule.name} needs a when and a then")
    return reading


def _header(reading, line, number):
    def add(table, name, value):
        if name in table:
            raise SocialCodeError(f"line {number}: {name} is already defined")
        table[name] = value

    if m := re.fullmatch(rf"rule ({NAME})\s*:", line):
        rule = Rule(m[1], number)
        add(reading.rules, m[1], rule)
        return rule
    if m := re.fullmatch(rf"project ({PROJECT}) revision ([1-9]\d*)(?: from ({PROJECT}) revision ([1-9]\d*))?", line):
        if reading.project:
            raise SocialCodeError(f"line {number}: one project line per file")
        reading.project, reading.revision = m[1], int(m[2])
        reading.forked_from = (m[3], int(m[4])) if m[3] else None
    elif m := re.fullmatch(rf'axiom ({NAME}) "([^"]+)"', line):
        add(reading.axioms, m[1], Axiom(m[1], number, text=m[2]))
    elif m := re.fullmatch(rf"axiom ({NAME}) from ({PROJECT}) revision ([1-9]\d*)", line):
        add(reading.axioms, m[1], Axiom(m[1], number, project=m[2], revision=int(m[3])))
    elif m := re.fullmatch(rf"means ({NAME}) from ({NAME})", line):
        if m[2] not in reading.axioms or not reading.axioms[m[2]].project:
            raise SocialCodeError(f"line {number}: {m[2]} is not an axiom taken from another project")
        add(reading.means, m[1], reading.axioms[m[2]])
    elif m := re.fullmatch(rf"means ({NAME})((?: {NAME})+)", line):
        add(reading.means, m[1], tuple(m[2].split()))
    else:
        raise SocialCodeError(f"line {number}: cannot read {line!r}")
    return None


def _clause(rule, line, number):
    kind, _, rest = line.partition(" ")
    rest = rest.strip()
    if kind == "@scale" and rest in SCALES:
        rule.scale = rest
    elif kind == "@layer" and rest in LAYERS:
        rule.layer = rest
    elif kind == "@group" and re.fullmatch(r"[a-z0-9_-]+(/[a-z0-9_-]+)*", rest):
        rule.groups.append(rest)
    elif kind in ("when", "then") and re.match(DOTTED, rest):
        (rule.whens if kind == "when" else rule.thens).append(_call(rest, number))
    else:
        raise SocialCodeError(f"line {number}: cannot read {line!r}")


def _call(text, number):
    target = re.match(DOTTED, text)[0]
    args, at = [], len(target)
    while text[at:].strip():
        m = TOKEN.match(text, at)
        if not m or m.end() == at:
            raise SocialCodeError(f"line {number}: cannot read {text[at:].strip()!r}")
        if m[1] is not None:
            args.append(m[1])
        elif m[2] is not None:
            args.append(float(m[2]) if "." in m[2] else int(m[2]))
        else:
            args.append(Word(m[3]))
        at = m.end()
    return Call(target, tuple(args), number)
