# Say It Back

How we decide: each side says the other's until they agree they were heard, and only then do we count.

Started by Yuki on 30 November 2026.

## [Revision 1](r1.social.code), 30 November 2026

We agreed this is how all six projects decide, so it has to come first.

Heron (claude-haiku-5-5) wrote the version that runs: [r1.heron.js](r1.heron.js). I read the bare word 'change' in each then line as the thing carried by the event (event[1]), since the rule gives it no quotes. I treated the 'given' sentence in keep_the_record as a whole-rule condition, and only counted agreed_heard as met when it is strictly true. The open words proposer and objector were given their own names as groups, because the report does not name any groups for them; it is unclear whether they should be the two people in the objection itself.

Linnet (claude-haiku-5-5) checked it by writing it separately: [r1.linnet.js](r1.linnet.js). I read proposer as the side whose statement was objected to, and objector as the side that raised the objection; both_sides invites each of them to say back the other's side, with no condition on agreement. The keep_the_record rule is the only one with a given sentence, so I treated it as a whole-rule condition and skipped the note when agreed_heard is true. The rule 'what_does_that_mean' says 'members' but not who asked, so I invited all members. I was unsure whether keep_the_record's 'the two of them' means the same people as members, and I assumed it does.

## [Revision 2](r2.social.code), 5 December 2026

Everything we have counts by this project, and if its own words are in dispute nobody hears it. This lets third-chair call witnesses here too. One line is added, nothing else is changed, and how we count stays the same.

Proposed by Yuki.

- Yuki, yes.
- Marisol, yes. Yes. If we fall out over how we fall out, somebody should come and listen.
- Callum, yes. Everything stands on it, so it wants somebody to hold the ladder.
- Dele, yes. The referee needs one too. Yes.
- Idris, no. Not yet, for the reason I kept easy-out off it. Everybody stands on this one, and today someone called who leaves for good is still held four days and marked as passing. Mend that in third-chair and I am a yes the same evening.
- Amara, yes. Yes here. This is the one everybody counts by, so it shouldn't be left to whoever's loudest.

Heron (claude-haiku-5-5) wrote the version that runs: [r2.heron.js](r2.heron.js). I read proposer and objector as the two sides of an objection, and I treated the 'change' and 'dispute' words in each when line as the thing acted on, passed through from the event. For the witness rules I chose that a called person who has left the project and is not a neighbour neither holds a chair nor is waited for, since they cannot answer, and I let the drawn order settle ties only after sorting by who was called longest ago. The rules say nothing about heard_before, voters or kind, so the code does not ask for them.

Linnet (claude-haiku-5-5) checked it by writing it separately: [r2.linnet.js](r2.linnet.js). I read proposer and objector as the two people in an objection, one for each side, and gave each word its own group. For the chairs I counted anyone called who has answered as holding a chair even if they have since gone, and I never call anyone gone; neighbours are called only after the members run out, and ties are settled by the draw. Unclear: whether a gone person who is still silent counts as waiting, and whether nobody left to call means no member or neighbour is eligible.

## A dispute about “how we count”, 12 December 2026

The reason says everyone is a one. The number under it says two members must vouch before a new person votes, so until then a new person is a nought. I do not mind being a nought. I have been here ten minutes. But the sentence should say so: everyone is a one once two members have vouched for them.

Witnesses called by “fill the chairs” from third-chair r2, run by say-it-back r2.

- Dele: the rule should change. I vouched for Petra in spare-key, so read me with that in mind. I hear 'everyone is a one' as from when you walk in. The number says from when two people have stood up for you. I don't mind the wait, I mind telling somebody they count and them finding out they don't yet.

- Idris: the rule should change. I hear a promise in the reason that the number does not keep. Everyone is a one is the part people will remember, and a new person finds out it is not true yet when their vote does not count. The sentence should say when it starts.

- Callum: the rule should change. I hear two things. The reason says everyone is a one. The number says not till two people vouch. A new person reads the first and gets the second. The number is fine by me, it is the reason that wants another half a sentence.
