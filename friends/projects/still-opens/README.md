# Still Opens

Bring a broken thing on an afternoon, we open it together, and leave a note for the next person.

Started by Nils on 5 December 2026.

## [Revision 1](r1.social.code), 5 December 2026

I have the iron (it is Callum's), a table and most of the screws. It is easier with a second pair of hands. Also the second pair of hands can talk.

Sedge (claude-haiku-5-5) wrote the version that runs: [r1.sedge.js](r1.sedge.js). I read fixer and bringer as the groups of those same names, and passed each through who() in the action it fills. For who_was_in_here I read the given sentence as a condition on the whole rule, and I read somebody has already opened this thing as any earlier opening, not only one made to try to fix it. The front_page rule has no words in its when, so its event is passed as the name alone, and its three actions are taken exactly as written.

Pipit (claude-haiku-5-5) checked it by writing it separately: [r1.pipit.js](r1.pipit.js). I read the given sentence in who_was_in_here as a condition on the whole rule, since it does not speak of one action, and I took opened_before as true only when the report says so. I read fixer and bringer as the groups of the same name. The rule leave_a_note keeps its note for the bringer without asking, because its words give no question to put to them.
