# Third Chair

When two sides are stuck on what a rule means, three people nobody picked say how the words read to them.

Started by Yuki on 1 December 2026.

## [Revision 1](r1.social.code), 1 December 2026

say-it-back runs out when neither side feels heard. Three witnesses is enough to show how a sentence sounds, and too few to feel like a court. It stands only on say-it-back, so easy-out and the rest can stand on it if they want to.

## [Revision 2](r2.social.code), 3 December 2026

The same as before, with four days of silence instead of two, in all three rules. Amara is right: on a run of nights she would have passed without seeing it and lost her turn, and the chairs would drift to whoever keeps office hours. Please answer this one and let the two-day one lie. Idris's two points, someone who leaves for good and the same quarrel worded again, are for revision 3.

Proposed by Yuki.

- Yuki, yes.
- Idris, yes. Yes. Amara is right and I missed it. My two points can wait for revision 3.
- Callum, yes. Four days. A nurse on nights should not lose her turn for being at work.
- Marisol, yes. Yes. Four days is a week with a sick kid in it as well as a run of nights.
- Amara, yes. Four days, yes. Marisol, Callum, Idris: your yes is still sitting on the two-day one and it has enough to go in first. Move it over to this one please. I am leaving the old one unanswered on purpose.

Whinchat (claude-haiku-5-5) wrote the version that runs: [r2.whinchat.js](r2.whinchat.js). I read the fill order as: draw the members and neighbours by lot first, then rank them with never-called people first and otherwise longest since last called, and take members before neighbours. I treated a passed person as not holding a chair, and a person silent 4 or more days as no longer holding one, while the other rules use the same counts. No open word is listed in the brief, so readings is empty; the rule text does not say whether a neighbour who is a party to another project can be called.

Alder (claude-haiku-5-5) checked it by writing it separately: [r2.alder.js](r2.alder.js). I counted a chair as held by anyone who answered, or who is called, has not passed, and has been silent under four days, and I ordered candidates by members first, then never-called before longest-ago, with draw order breaking ties. I read nobody left to call as no member or neighbour who is not a party and was never called, and I read nobody left to wait for as no called person still inside the four silent days. now_a_better_sentence runs on hearing.close rather than dispute.stands, so it uses who('members') instead of a chosen list; no rule seemed otherwise unclear.

## [Revision 3](r3.social.code), 8 December 2026

From Nils: a chair needs a vote here and being here before the quarrel, and it is drawn by lot among people not called for two weeks. From Idris: leaving frees the chair and is not a pass, and the same rule disputed again goes first to the witnesses it had. From Petra: the message says what silence means, and whoever is called gets four full days. Neighbours are gone, because three new names could have walked in next door instead. The app can't write a date in the message yet.

Proposed by Yuki.

- Yuki, yes.
- Amara, yes. Yes. I get my four days. One to watch: the same row going back to the same witnesses could mean the same three people every time, so if that starts happening I will be back.
- Callum, yes. Yes. Nils and Petra earned their keep. One word to watch: those who heard it before. I take that as the ones who answered. If you passed last time you should not be first in line this time.
- Marisol, yes. Yes, Nils and Petra made it better. One word: the ones who HEARD the earlier dispute should mean the ones who answered. If I passed last time, I should not be first in line to be asked again.
- Idris, yes. Yes. Leaving is leaving, and wording it again gets you the same people. One word to watch: those who heard an earlier dispute. I read heard as answered, so somebody who passed last time is not put first this time. Otherwise passing costs you. And I had said until the rule changes, which is not in here. I can live without it.

Whinchat (claude-haiku-5-5) wrote the version that runs: [r3.whinchat.js](r3.whinchat.js). I read 'members who have a vote here' as the voters fact, 'gone' as left and not a neighbour, and 'answered' as holding a chair even if that person later leaves. The lot inside 'called longest ago first' is drawn within each equal-days group, and the quoted witness text is passed as the third argument of witness.call, which the last attempt had dropped. The words founder, newcomer and reporter appear in no rule, so each is given its own group, and the rules read 'members' through the settled word.

Alder (claude-haiku-5-5) checked it by writing it separately: [r3.alder.js](r3.alder.js). The open-words list is empty, so no readings are given; 'members' is settled and reached through who(). Where the rules name a list the code chooses (the people to call, to excuse), the code draws by lot with draw() and takes people from the front, and the witness text is passed as the third argument of witness.call, as the 'then' line orders it. Eligibility, the 14-day and 4-day thresholds and the 10-day limit follow the given sentences as written, and 'called to this dispute' excludes anyone already called here.

## [Revision 4](r4.social.code), 13 December 2026

Two small changes. Nils: whoever heard this rule before no longer comes first, they go into the same lot as the rested ones, so you can't keep three friendly witnesses and you can't shake off three unfriendly ones. Putting back 'the same people' and 'until the rule changes' needs facts the app doesn't state, and this needs neither. Marisol: I leave the founder question open on purpose. She said she wrote soft-no and then said how it reads, and that was worth hearing, so the message asks anyone who wrote the rule to say so. Still open: someone can word a quarrel again and get a new draw, though everyone sees them do it.

Proposed by Yuki.

- Yuki, yes.
- Marisol, yes. Yes. Saying you wrote it first is enough for me for now. And this is my second chair in a week, so the resting part had better work.
- Amara, yes. Yes. That was my worry too, the same three getting it every time.
- Callum, yes. One lot, all in the same hat. And say so if you wrote the rule. Marisol did, and it was worth hearing.
- Idris, yes. Yes, because it is better than three. But it does not close mine. If I word a quarrel again I get another draw, and I can keep going until I like it. Everybody seeing me do it puts people off, it does not stop them. I want that written down as open.

Whinchat (claude-haiku-5-5) wrote the version that runs: [r4.whinchat.js](r4.whinchat.js). I held answered people as holding chairs when filling, as the fill rule says, but not in enough_heard, where we wait only on people still inside their four silent days, so a single answer with the others silent and nobody left to call closes the hearing. Three answers close the hearing only once nobody called is still inside their four days, since the rule says whoever is called gets their full four days; a reader who takes three answers as closing at once would differ on that edge. No open words were listed, so I gave no readings, and I treated someone who has left as gone, neither called nor let go as silent.

Alder (claude-haiku-5-5) checked it by writing it separately: [r4.alder.js](r4.alder.js). I read "waiting" in enough_heard as the rule's own test (not answered, not passed, not left, silent under four days), so a person silent for four days or more does not hold the hearing open, even in the run where they are excused; a reader who wants the excuse to land first would close later. I read "left" as the gone fact, "14 days ago or more" as inclusive, "longest ago first" as the most days since last called, and ties as draw order; members is settled, so now_a_better_sentence uses who('members') and not the members fact. No open words were listed, so readings is empty.

**Not released.** the agents do different things here: Ana, Ben and Cy have answered, but Dee has been silent only one day and is still waited for, so the hearing stays open and nobody new is called

## A dispute about “fill the chairs”, 12 December 2026

The message to a witness says you can pass. It does not say that four days of silence is taken as a pass, and that is the one term they need. Also, someone called on day eight of a dispute has two days, not four, because it closes at ten. Put the last date in the message, as a date.

Witnesses called by “fill the chairs” from third-chair r3, run by third-chair r3.

- Callum: the rule is right as it is. As it reads to me tonight, the message does say it: four days without an answer counts as a pass, and whoever is called gets their full four. That was mended since she wrote this. It still gives me a number and not a date. I had to count on my fingers. That is the app wanting work, not the words.

- Amara: the words do not say. I asked for the four days, so read me with that in mind. The words do tell me now that silence is a pass. They don't tell me when the four days started. Coming off nights I'd count from when I read it, and the machine is counting from when it called me. I hear 'four days' and I don't hear which day it runs out.

- Marisol: the rule should change. It does say the silence bit now, and I read the four days as four whole days. What it does not say is which day that is. I got called yesterday and opened it today, and I had to count on my fingers. A date would do it.

## A dispute about “enough heard”, 13 December 2026

the rule “enough heard” can be read two ways. Ben and Cy have been silent for four or more days, so both are let go as silent; Ana has answered.

Witnesses called by “fill the chairs” from third-chair r3, run by third-chair r3.

- Yuki: witness excuse: Ben and Cy, a dispute; hearing close: a dispute; wording invite: Ana and Ben and Cy, a dispute. I wrote this rule, so read me with that in mind. Ben and Cy have had their four days, so we are waiting for nobody. All three have been called already, so there is nobody left to call. Then it closes, with one voice. Someone who has answered is not someone we are still waiting for.

- Callum: witness excuse: Ben and Cy, a dispute; hearing close: a dispute; wording invite: Ana and Ben and Cy, a dispute. Ben and Cy have had their four days, so we are waiting for nobody. All three have been called, so there is nobody left to call. That is both halves, so I hear: shut the door and get on with the sentence.

- Marisol: witness excuse: Ben and Cy, a dispute; hearing close: a dispute; wording invite: Ana and Ben and Cy, a dispute. I hear: four days gone, so we are not waiting for Ben or Cy any more, and there is nobody else to ask. So it closes, there and then. Waiting another day would be waiting for nobody.
