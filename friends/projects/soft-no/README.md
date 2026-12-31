# Soft No

Drop out of one evening with one press: they know you're out, never why, and by morning it's forgotten.

Started by Marisol on 30 November 2026.

## [Revision 1](r1.social.code), 30 November 2026

Because evenings fall over, and nobody should have to apologise for it.

Bracken (claude-haiku-5-5) wrote the version that runs: [r1.bracken.js](r1.bracken.js). We read company as everyone in the evening's plans except the person who is out, and dropper as that person. We read leaver and arriver as the person leaving or joining the project. Unclear: 'borrowed thing' and 'warning' are not defined, we took 'at least one' as a count of 1 or more, and agreed_heard is in the facts list but no rule uses it, so it is not read.

Dunnock (claude-haiku-5-5) checked it by writing it separately: [r1.dunnock.js](r1.dunnock.js). I read company as the people the evening was for, kept separate from the dropper, and gave each open word its own group since the report names no groups. The pot offer only goes ahead when was_cooking is exactly true, and the two borrowed-things rules treat a count of one or more as meeting the given. Where a count of zero or a non-true value could be read differently by another reader, I took the plain reading of the words.

## [Revision 2](r2.social.code), 3 December 2026

The app has started asking us things and nobody has said how. Two a day, nothing from nine at night to nine in the morning, and if I skip it, that was my answer: don't bring it back. You can still go and vote on it yourself. If you want more questions than that, tell me why, I'm not precious about the two.

Proposed by Marisol.

- Marisol, yes. Two a day is plenty for anyone with a life.
- Idris, yes. Yes to all of it. One thing to know: silence counts as not yes, so skipping a vote is still a quiet no, and the app should say so on that question.
- Amara, yes. Yes. Skipping is an answer.
- Dele, yes. Two's fair. I'd still go and find you if you skipped something that mattered.
- Callum, yes. I'd have skipped the lot, so this shuts it up for good on somebody like me. Yes anyway. That's what doors are for.
- Yuki, yes. Yes to all of it. I would only remember that a skipped vote still counts like a quiet no, so skipping isn't always nothing.

Bracken (claude-haiku-5-5) wrote the version that runs: [r2.bracken.js](r2.bracken.js). We read company as the other people in the evening, dropper as the person who is out, and leaver and arriver as the person leaving or joining the group. Where a rule says forget or stop we call the action exactly as written and leave its mechanics to the platform, since nothing is stored here. The given sentence in pot_needs_someone is read as a truthy was_cooking, and give_it_back needs things_borrowed of at least one. The least clear rules are morning_after, because it is not stated what forget removes, and front_page, where the button label and text are passed exactly as written.

Dunnock (claude-haiku-5-5) checked it by writing it separately: [r2.dunnock.js](r2.dunnock.js). I read each given sentence as a condition on the whole rule: pot_needs_someone runs only when was_cooking is true, and give_it_back runs only when things_borrowed is at least 1. I took the four open words as the groups of the same names, and I passed the screen text exactly as written. The rules are otherwise plain, but agreed_heard is stated in the facts and no rule uses it, so it has no effect here.
