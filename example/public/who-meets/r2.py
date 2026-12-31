"""Who Meets, revision 2. Written by Swift from its social.code."""


def convene(event, do, who):
    """who-meets revision 2, line 12"""
    match event:
        case ['reading.disputed', topic, *_]:
            do('meeting.invite', who('members'), topic)
            do('meeting.invite', who('objector'), topic)
            do('meeting.invite', who('unconnected'), topic)

def count_acceptance(event, do, who):
    """fair-count revision 1, line 6"""
    match event:
        case ['reading.proposed', *_]:
            do('weight.longest', 1.5)
            do('weight.trusted', 2)
            do('weight.newcomer', 0)
            do('accept.quorum', 3)
            do('accept.share', 0.75)

def offer_turn(event, do, who):
    """right-of-reply revision 3, line 9"""
    match event:
        case ['decision.open', topic, *_]:
            do('turn.offer', who('objector'), topic)
            do('notice.translate', who('objector'), topic)

def passing_is_fine(event, do, who):
    """right-of-reply revision 3, line 15"""
    match event:
        case ['turn.pass', topic, *_]:
            do('decision.continue', topic)

RULES = [
    (convene, 'who-meets', 2),
    (count_acceptance, 'fair-count', 1),
    (offer_turn, 'right-of-reply', 3),
    (passing_is_fine, 'right-of-reply', 3),
]
