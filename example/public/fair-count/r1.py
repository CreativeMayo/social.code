"""Fair Count, revision 1. Written by Tern from its social.code."""


def count_acceptance(event, do, who):
    """fair-count revision 1, line 6"""
    match event:
        case ['reading.proposed', *_]:
            do('weight.longest', 1.5)
            do('weight.trusted', 2)
            do('weight.newcomer', 0)
            do('accept.quorum', 3)
            do('accept.share', 0.75)

RULES = [
    (count_acceptance, 'fair-count', 1),
]
