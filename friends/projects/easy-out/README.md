# Easy Out

Leaving for good: one step, no reason, your things go with you and what you borrowed goes back.

Started by Idris on 30 November 2026.

## [Revision 1](r1.social.code), 30 November 2026

Every place I've seen go bad was hard to leave first. If the door is easy, staying means something.

Marten (claude-haiku-5-5) wrote the version that runs: [r1.marten.js](r1.marten.js). We read 'leaver' as the member who is leaving and 'arriver' as the member who is arriving, and gave each a group of its own. For give_it_back we read 'Only if ... at least one borrowed thing' as things_borrowed >= 1 and applied it to the single return.ask action; agreed_heard is not used by any rule because no rule's words ask for it. The rule let_them_go has no given sentence, so we read its three actions as unconditional; it is unclear whether 'Nobody should have to win an argument' implies agreed_heard should gate it, and we did not add that.

Plover (claude-haiku-5-5) checked it by writing it separately: [r1.plover.js](r1.plover.js). I read leaver as the person whose member.leaving event fired, and arriver as the person whose member.arriving event fired. I treated the given sentence in give_it_back as a condition on the whole rule, since it has only one action, so the return request is skipped when things_borrowed is 0. agreed_heard is stated in every trial but no rule uses it, and door_sign names no person, so its action takes no who().

## [Revision 2](r2.social.code), 1 December 2026

Idris said my worry back exactly, so this is only the sentence we both meant. Leaving turn-up doesn't send Callum's ladder home; leaving spare-key does. If you leave everything, you leave spare-key too, so it still goes back. Nothing else is changed.

Proposed by Yuki.

- Yuki, yes. It is what Idris said back to me.
- Idris, yes. Yes. That is what I should have written on Monday.
- Dele, yes. Leave my gym, keep the ladder. Makes sense.
- Callum, yes. My ladder stays put if you only leave the gym. Right.
- Marisol, yes. Yes. Drop the gym, keep the ladder. That is how I would have read it out loud anyway.
- Amara, yes. Yes. You can leave the gym and keep the ladder.

Marten (claude-haiku-5-5) wrote the version that runs: [r2.marten.js](r2.marten.js). I read leaver as the person leaving the project and arriver as the person joining it, and I gave each the word itself as its group. The given sentence on give_it_back is treated as a condition on the whole rule, so it fires only when things_borrowed is at least one; a count of zero asks for nothing. The when lines name no event words, so the events carry only their names, and no rule needs the agreed_heard fact.

Plover (claude-haiku-5-5) checked it by writing it separately: [r2.plover.js](r2.plover.js). I read the given sentence in give_it_back as a condition on the whole rule: return.ask runs only when things_borrowed is 1 or more, and agreed_heard is unused because no rule asks for it. The member.leaving and member.arriving events carry no words beyond their names, so their event lists hold only the name. I read leaver and arriver as the groups of the same names, and the rules themselves seem clear.

## [Revision 3](r3.social.code), 13 December 2026

Petra joined spare-key a week ago and was shown no warning, and I left her objection sitting for the whole week. She is right. The words are in the rule now, so anyone can check them. Writing them down does not prove the app shows them before you sign. Somebody new has to join and tell us, and until then I would call it unproven.

Proposed by Idris.

- Idris, yes.
- Amara, yes. Yes. Plain enough to read half asleep. And yes, unproven until somebody new actually sees it before they sign.
- Marisol, yes. Yes. I can picture somebody reading that and still wanting to come in. And I like that you say it is unproven until somebody new actually sees it.
- Callum, yes. Plain enough to read on a doorstep. And right to call it unproven till somebody new walks in and says they saw it.
- Dele, yes. Plain words, and he says it is not proven. Next one through the door tells us if they saw it.
- Yuki, yes. Yes. My mother could follow that sentence. And you are right that it is unproven until somebody new has seen it.

Marten (claude-haiku-5-5) wrote the version that runs: [r3.marten.js](r3.marten.js). I read the given sentence in give_it_back as a count of lent things still held in the project being left, and took at least one as the condition, so zero means the return is not asked. I treated the warning text and the door sign as fixed wording passed unchanged, and I did not use the agreed_heard fact because no rule needs it. The rule say_before_joining says the copies 'do not come back', which I took as a statement of fact to show, not as an action to perform.

Plover (claude-haiku-5-5) checked it by writing it separately: [r3.plover.js](r3.plover.js). I read the give_it_back condition as applying to its one action, and took 'at least one thing lent' to mean things_borrowed of 1 or more. I did not check agreed_heard, because no rule asks for it. The phrase 'a thing that was lent in the project they are leaving' is the one place two careful readers might differ, since it could also cover things lent from other projects.

## A dispute about “say before joining”, 12 December 2026

It says you should know what does not come back before you sign, not after. I joined spare-key today, which carries this rule at revision 2. I was shown four lines about tools and no warning, before or after. Either it is not running or it is not being shown. The rule also does not say what the warning says. Write the words into the rule, then I can check them.

No rule running here calls anyone, so nobody was asked.
