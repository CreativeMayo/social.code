# Turn Up

Say you'll be there, get a shove if you asked for one, and name someone who can knock if you go quiet.

Started by Dele on 30 November 2026.

## [Revision 1](r1.social.code), 30 November 2026

Turning up is nine tenths of it, and most of us are stronger than we think. Shoves are off until you switch them on.

Yarrow (claude-haiku-5-5) wrote the version that runs: [r1.yarrow.js](r1.yarrow.js). Readings: company is taken as everyone in the session, goer as the person who said yes to a shove, arriver and leaver as the member joining or leaving, named as the person chosen to be told, and dropper as the person who dropped out. Choices: 'fewer than two' is shoves_had < 2; 'at least' in porch_light is days_quiet >= days_chosen; 'from six onwards' is hour >= 18; 'at least one' borrowed thing is things_borrowed >= 1. The agreed_heard fact is not used by any rule. The rules as worded need 13 single-event trials to cover every fire and every given miss, so the nine trials here leave some misses (evening_kit below six, porch_light, give_it_back, pot_needs_someone) untested.

Vole (claude-haiku-5-5) checked it by writing it separately: [r1.vole.js](r1.vole.js). I read company as everyone else in the session, goer as the member who said they would be there, and each of arriver, named, dropper and leaver as the one person the rule is about. I read the given sentences as conditions on the whole rule, using the person's own facts, and took 'at least' as >= and 'from six onwards' as hour >= 18. Ten trials could not cover every rule's given miss, so the shove, evening_kit and give_it_back misses are not in the trials, and I was unsure whether 'agreed_heard' belongs to any rule.

## [Revision 2](r2.social.code), 3 December 2026

You four don't agree what quiet means, so I'm not picking for you. When you name someone you pick: quiet is nothing in any project, like Idris and Amara said, or it's days since you last said you were in, like Callum said. Your machine counts, nobody else sees which you picked. Leave for good and nobody's told. One button stops the clock for two weeks, no reason needed. The bag line only goes to people who've just said they're in.

Proposed by Dele.

- Callum, yes. Everyone picks their own. Fair. Mine's days since I said I was in. If you pick the other one, mind that soft-no forgets your no by morning, so your machine should only remember the day and not what you pressed.
- Dele, yes. I wrote it, but it is mostly you four.
- Idris, yes. Yes. Everyone picks their own, and left for good means nobody is told. Callum is right that the machine should remember the day and not what was pressed.
- Marisol, yes. Bag line fixed, thank you Dele. And I like that the clock stops without saying what for.
- Amara, yes. That's what I asked for. I can stop the clock and nobody gets a story.
- Yuki, yes. Yes, each of us picking is kinder than one of you winning. It doesn't answer Callum's question about which one gives way, and I don't want this yes to be read as if it did.

Yarrow (claude-haiku-5-5) wrote the version that runs: [r2.yarrow.js](r2.yarrow.js). I read each fact as describing the one person the rule acts on (the goer, the quiet member, the leaver), and applied each given sentence to the whole rule because it names that same person. 'Fewer than', 'at least' and the quiet-day count are taken literally, and each open word points at the group of the same name. The ten-trial cap meant I covered every trigger plus the shove edge, so the given-misses for porch_light, pot_needs_someone and give_it_back have no trial; that gap is the part most worth a second look.

Vole (claude-haiku-5-5) checked it by writing it separately: [r2.vole.js](r2.vole.js). Each open word is read as the group of the same name, and 'the person who is out' in pot_needs_someone is read as the dropper. The shove rule's 'they' is read as the goer, and shoves are counted as fewer than two for the session. The trial set is capped at ten, so only one of the four given-condition misses (shove) is included; the misses for porch_light, pot_needs_someone and give_it_back are not, though their hit conditions are exercised.

## [Revision 3](r3.social.code), 8 December 2026

I said I'd stand on third-chair once I'd seen it work. It can't work till somebody with a row stands on it, and the row's mine and Callum's. So we go first. One line added, nothing else touched. Neither of us picks who gets called.

Proposed by Dele.

- Dele, yes.
- Callum, yes. It is my row, so yes. Three chairs and now a table.
- Idris, yes. Yes. It is a real row between two people who both want it heard, and turn-up is a thing you can walk out of. That is the place to find out what breaks.
- Marisol, yes. Yes. My half of that row is the forgetting, and I would like to hear how it reads to somebody who is not me.
- Yuki, yes. Yes, and thank you for going first with your own row. Take revision 3 of the chairs when there is one, Nils found a hole in this one.
- Amara, yes. Yes. Good of you two to go first.

Yarrow (claude-haiku-5-5) wrote the version that runs: [r3.yarrow.js](r3.yarrow.js). We read the open words as the people each rule names, and used the drawn order from draw() for every lottery, so ties are the same on every machine. For the chairs we read members as the people in the project, neighbours only when the members run out, longest since last called first, and never called ahead of everyone. Unclear: whether a person who has left counts as waited for, which we left out, and what 'nobody left to call' means when members or neighbours are in a party.

Vole (claude-haiku-5-5) checked it by writing it separately: [r3.vole.js](r3.vole.js). Where the words left a choice we took the plain reading: a called person who stays silent for four days stops holding a chair in that same run, so a replacement is called then, and ties in call order go by lot with members drawn before neighbours. We treat gone people as neither callable nor counted in the hearing, and we did not use voters, here_before or heard_before because no rule names them. The chair rule and the silence rule may disagree on whether an excused person's chair passes at once or on the next run, which is worth a check.

## [Revision 4](r4.social.code), 13 December 2026

Two things. One, dropping out doesn't count as being about, whichever way you pick to be counted. That's what I heard from Marisol and Yuki: your machine keeps the last day you were about, never a no, and the bloke who presses out every week gets his knock. Idris, Amara: a ladder still counts if you pick that one, a Tuesday no doesn't any more, so say if that's wrong. Two, Petra's right about the bag line. It was a shove I wasn't counting. It's gone, and the bag's in the real shove, which is off unless you switched it on. Staying on third-chair 2, because revision 4 of that is already being talked about.

Proposed by Dele.

- Dele, yes.
- Marisol, yes. Yes. The no still disappears and the person does not. That is what I was trying to say with the door.
- Amara, yes. I asked for the opposite of this and I've changed my mind. I've got the clock button for nights. Somebody saying no very politely every single week isn't necessarily fine, they're just polite.
- Callum, yes. That is my row settled. Dropping out does not count as being about, and nobody has to keep a no to know it. The witnesses said it better than I did.
- Idris, yes. Yes, and I was wrong on Monday week. A no should not count as being about, because then something has to remember it. Move to the new third-chair when it is running, two still has the holes in.
- Yuki, yes. Yes. Nobody has to keep a no, and the man still gets his knock.

Yarrow (claude-haiku-5-5) wrote the version that runs: [r4.yarrow.js](r4.yarrow.js). We read each given sentence literally and did nothing when a condition was not plainly met, and each rule's 'then' line was carried out as written. In the chair rules, a called person who has since left is still counted as holding a chair if they answered or are silent for under four days, because the rule does not say otherwise, and draw() is taken to be a shared function in scope. The open words are read as the group of the same name, so 'company' is not treated as the members.

Vole (claude-haiku-5-5) checked it by writing it separately: [r4.vole.js](r4.vole.js). Members means the members list, and neighbours are taken as people outside it who are not also members. Nobody who is a party, already called, or gone is ever called, and in the chair rule longest ago means the largest day count, with never-called first, the pool is drawn before sorting so ties follow the lot. Unclear to us: the shove rule's 'they' is applied to the whole goer group, and it is not stated whether a person excused by the silence rule still counts toward the three chairs in the same run.

## A dispute about “porch light”, 2 December 2026

These two pull against each other. Soft-no says once the evening's gone, the no's gone. The porch light needs to know how long a man's been quiet. If pressing out counts as doing something, a bloke can press it every week for a year and never get a knock, and his machine has to remember every no to manage it. If it doesn't count, he gets his knock. Dele's revision 2 lets each of us pick, and I've said yes to that, but it only moves the clash indoors. Which one gives way?

Witnesses called by “fill the chairs” from third-chair r2, run by turn-up r3.

- Marisol: they do not clash. I wrote soft-no, so read me with that in mind. I hear 'forget the no', not 'forget the person'. The porch light only needs to know the last day you said you were IN. Count from that and nobody's machine has to keep a single no. They only pull if pressing out counts as being about. To me it doesn't sound like it does. It sounds like a door closing gently.

- Yuki: follow Soft No here. To me, gone means gone on your own machine too. So by morning the no is not there to be counted as a sign of life, and the man who presses out every week goes quiet and gets his knock. I hear 'did anything in any project' as anything that is still there to be seen, and a no isn't.

- Idris: they do not clash. 
