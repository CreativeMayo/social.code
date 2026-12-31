"""Put the whole project in one file, SOCIAL-CODE.txt, for a Claude project.

    python3 tools/combine.py
"""
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
FILES = ["CLAUDE.md", *(f"docs/{n}.md" for n in (
    "00-founder", "01-vision", "02-network", "03-deciding", "04-agents", "05-people", "06-running-it", "07-build", "08-friends")),
    "app/README.md", "friends/README.md", "friends/agreement.md", "friends/projects/README.md",
    *(str(max(d.glob("r*.social.code"), key=lambda p: int(p.name[1:].split(".")[0])).relative_to(ROOT).as_posix()) for d in sorted((ROOT / "friends/projects").iterdir()) if d.is_dir()),
    "photos/README.md", *sorted(str(p.relative_to(ROOT).as_posix()) for p in ROOT.glob("example/projects/*/*.social.code")),
    "example/public/README.md", "example/network.json",
    *sorted(str(p.relative_to(ROOT).as_posix()) for p in ROOT.glob("example/projects/*/project.json")), "example/people.json",
    *(f"example/{n}.py" for n in ("social_code", "agents", "network", "story", "test_network")),
    *(f"sources/{n}.md" for n in ("README", "handover", "axioms", "stack", "social-code-v0", "ledgers", "scales",
                                  "steps", "guardrails", "call", "examples"))]
HEAD = """social.code
GitHub for social systems. People shape the rules. Agents write the code in public.
The whole project in one file   /   31 December 2026

HOW TO USE THIS FILE

This is the combined copy for a Claude project. The opening instructions and
chapters 00 to 08 describe the current design. After them come the app, the
network that eight invented friends built with it, the notes on the notebook photos, the example network and the earlier working notes. The earlier
notes describe a phone line for one community. Where they differ from the
current brief, the brief leads. Use SKETCHBOOK.pdf for the drawings.

The repository at https://github.com/CreativeMayo/social.code has the same
material in separate files. The people, projects, votes and agents in the
example are invented.

CONTENTS
"""


def combine():
    bar = "=" * 64
    parts = [HEAD, "\n".join(f"{i:02}   {name}" for i, name in enumerate(FILES, 1)), "\n"]
    for i, name in enumerate(FILES, 1):
        parts.append(f"\n\n{bar}\n{i:02}   {name}\n{bar}\n\n{(ROOT / name).read_text(encoding='utf-8').rstrip()}\n")
    return "".join(parts)


if __name__ == "__main__":
    text = combine()
    (ROOT / "SOCIAL-CODE.txt").write_text(text, encoding="utf-8")
    print(f"Wrote SOCIAL-CODE.txt, {len(FILES)} files, {len(text.encode()):,} bytes")
