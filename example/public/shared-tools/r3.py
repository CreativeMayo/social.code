"""Shared Tools, revision 3. Written by Kestrel from its social.code."""


def fix_or_replace(event, do, who):
    """shared-tools revision 3, line 10"""
    match event:
        case ['tool.breaks', tool, *_]:
            do('decision.open', tool)
            do('turn.wait', 48)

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
            do('turn.offer', who('owner', 'borrower'), topic)
            do('notice.translate', who('owner', 'borrower'), topic)

def passing_is_fine(event, do, who):
    """right-of-reply revision 3, line 15"""
    match event:
        case ['turn.pass', topic, *_]:
            do('decision.continue', topic)

def convene(event, do, who):
    """who-meets revision 1, line 8"""
    match event:
        case ['reading.disputed', topic, *_]:
            do('meeting.invite', who('members'), topic)

RULES = [
    (fix_or_replace, 'shared-tools', 3),
    (count_acceptance, 'fair-count', 1),
    (offer_turn, 'right-of-reply', 3),
    (passing_is_fine, 'right-of-reply', 3),
    (convene, 'who-meets', 1),
]
