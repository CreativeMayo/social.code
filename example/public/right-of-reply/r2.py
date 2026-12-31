"""Right of Reply, revision 2. Written by Lark from its social.code."""


def offer_turn(event, do, who):
    """right-of-reply revision 2, line 8"""
    match event:
        case ['decision.open', topic, *_]:
            do('turn.offer', who('affected'), topic)

def passing_is_fine(event, do, who):
    """right-of-reply revision 2, line 13"""
    match event:
        case ['turn.pass', topic, *_]:
            do('decision.continue', topic)

def count_acceptance(event, do, who):
    """fair-count revision 1, line 6"""
    match event:
        case ['reading.proposed', *_]:
            do('weight.longest', 1.5)
            do('weight.trusted', 2)
            do('weight.newcomer', 0)
            do('accept.quorum', 3)
            do('accept.share', 0.75)

def convene(event, do, who):
    """who-meets revision 1, line 8"""
    match event:
        case ['reading.disputed', topic, *_]:
            do('meeting.invite', who('members'), topic)

RULES = [
    (offer_turn, 'right-of-reply', 2),
    (passing_is_fine, 'right-of-reply', 2),
    (count_acceptance, 'fair-count', 1),
    (convene, 'who-meets', 1),
]
