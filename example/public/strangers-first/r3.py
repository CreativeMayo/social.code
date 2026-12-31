"""Strangers First, revision 3. Written by Moth from its social.code."""


def only_me(event, do, who):
    """strangers-first revision 3, line 8"""
    match event:
        case ['reading.proposed', *_]:
            do('accept.quorum', 1)
            do('accept.share', 1)

RULES = [
    (only_me, 'strangers-first', 3),
]
