# Spare Key

Lending tools: who has what, when it's due back, and mending it when it breaks.

Started by Callum on 30 November 2026.

## [Revision 1](r1.social.code), 30 November 2026

I've got more tools than I can use at once and so have you. Agreed on the chat.

Fennel (claude-haiku-5-5) wrote the version that runs: [r1.fennel.js](r1.fennel.js). I read owner as the person who lent the tool and borrower as the person who has it; leaver and arriver are whoever is leaving or joining the group. I took 'past the day it was due' as days_late above 0, 'had a reminder' as at least one, and 'still late' as days_late above 0 with the owner not yet reminded. The rules say nothing about who counts as a member beyond that, and agreed_heard is stated in the facts but no rule uses it, so I left it unused; the 'settled' rules were taken as written.

Siskin (claude-haiku-5-5) checked it by writing it separately: [r1.siskin.js](r1.siskin.js). I read owner, borrower, leaver and arriver as the plain roles in each rule, each as its own group. I took 'past the day it was due' as days_late greater than zero, and 'already had a reminder' as a count of one or more; 'given' sentences are read as all their parts needing to hold. The 'agreed_heard' fact is listed but no rule's condition uses it, so it is never read, and the 'a thing' placeholder in member events is my choice since the rules say to use things.

## [Revision 2](r2.social.code), 3 December 2026

Dele's right, 'still late' had no clock in it. Two full days after the borrower's reminder before the owner hears. Also takes easy-out revision 2, so leaving the gym doesn't send a ladder home.

Proposed by Callum.

- Callum, yes. Two days. Then I put my boots on.
- Dele, yes. Two days is plenty. Sander is coming Friday regardless.
- Marisol, yes. Yes. Two days is kind.
- Yuki, yes. Yes. Two days, and then a person at the door.

Fennel (claude-haiku-5-5) wrote the version that runs: [r2.fennel.js](r2.fennel.js). The rule go_and_get_it says the borrower 'had a reminder', so the code also requires at least one borrower reminder, not only two full days since the last one. The rule one_nudge reads 'hasn't had a reminder yet' as exactly zero prior reminders. The four open words are read as the groups of the same name, and 'days past the day it was due' is read as strictly more than zero.

Siskin (claude-haiku-5-5) checked it by writing it separately: [r2.siskin.js](r2.siskin.js). I read owner and borrower as the two people named on a lent tool, and leaver and arriver as the person leaving or joining the project. I took 'past the day it was due' as days_late above zero, 'two full days' as days_since_nudge of at least two, and 'at least one thing' as things_borrowed of one or more. go_and_get_it relies on days_since_nudge alone to show the borrower was reminded, and say_so_and_we_mend_it has no given sentence, so both invites always go out. No rule uses agreed_heard.

## [Revision 3](r3.social.code), 9 December 2026

Callum heard me, so here is the sentence. The borrower says yes to the date. When the owner says it is back, both notes close and the reminders stop. Nothing else is touched. Not settled: what happens if the borrower never says yes to the date. Callum, that one is yours, they are your tools.

Proposed by Petra.

- Petra, yes.
- Callum, yes. Better than I would have written it. If the borrower never says yes to the date then there is no date. The tool is still lent, it just cannot be late, and I go round and ask him like a person. No new rule wanted for that.
- Dele, yes. The sander went back Saturday and on paper I have still got it. Yes.
- Marisol, yes. Yes. Things should get to come home on paper too.
- Yuki, yes. Yes. A date both people have said is a different thing from a date. Callum, the borrower who never answers is still yours to word.

Fennel (claude-haiku-5-5) wrote the version that runs: [r3.fennel.js](r3.fennel.js). I read owner, borrower, leaver and arriver as the groups of the same names. I took back_again's given sentence as a condition on the whole rule, so nothing happens unless owner_has_it is true. For go_and_get_it I took 'at least two full days ago' to mean days_since_nudge of 2 or more, and 'owner hasn't been told yet' to mean owner_reminders of 0. Rules with no given sentence, such as both_know_the_date, do not check agreed_heard, and the member rules use who('leaver') or who('arriver') because their when lines name no words.

Siskin (claude-haiku-5-5) checked it by writing it separately: [r3.siskin.js](r3.siskin.js). I read every given sentence as a condition on its whole rule, and read 'past the day it was due' as days_late above zero and 'at least two full days ago' as days_since_nudge of two or more with at least one borrower reminder already sent. Rules with no given sentence (both_know_the_date, say_so_and_we_mend_it, let_them_go, say_before_joining) fire on their event alone, so I did not check agreed_heard here, which is the main open choice. The rules were clear otherwise; the unclear point is whether a date.agreed event should be trusted without agreed_heard being true.
