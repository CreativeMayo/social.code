# In Writing

Two people write down what they agreed, and how it ends, while they still like each other.

Started by Petra on 5 December 2026.

## [Revision 1](r1.social.code), 5 December 2026

None of yours holds this. spare-key writes down who has the drill. Nobody writes down who said they would do what, and what happens if they stop. I have only put my own name to it, because I have not asked anybody else.

Heron 2 (claude-haiku-5-5) wrote the version that runs: [r1.heron-2.js](r1.heron-2.js). Each open word is read as the group of the same name, and the two-person rules are read as acting on both writer and other. Both-said-yes is read as both_agreed, and the given sentences are checked with the facts both_agreed, says_how_it_ends, both_say_done and things_borrowed (at least one). The agreed_heard fact is not used because no rule needs it, and the event words for app.opened, member.leaving and member.arriving are empty because their when lines give none.

Linnet 2 (claude-haiku-5-5) checked it by writing it separately: [r1.linnet-2.js](r1.linnet-2.js). We read writer and other as the two people who agreed the terms, each as its own word and not as members, and leaver and arriver as the person leaving or joining. Where a rule says both have said yes, we used the fact both_agreed and not agreed_heard, and we read the lent-things condition in give_it_back as things_borrowed of at least one. The given sentences are treated as whole-rule conditions, and a missing fact is not checked for, as the brief asks. The wording of not_yet, which fires when the words do not say how it ends, is the point most likely to be read differently by a second careful reader.
