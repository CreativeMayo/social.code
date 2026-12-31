rules['read_it_first'] = function (event, facts, act, who) {
  act('terms.show', who('writer'), event[1]);
  act('terms.show', who('other'), event[1]);
};
rules['two_copies'] = function (event, facts, act, who) {
  if (!(facts('both_agreed') && facts('says_how_it_ends'))) return;
  act('note.keep', who('writer'), event[1]);
  act('note.keep', who('other'), event[1]);
};
rules['not_yet'] = function (event, facts, act, who) {
  if (!(facts('both_agreed') && !facts('says_how_it_ends'))) return;
  act('note.send', who('writer'), 'You have not said how it ends. Add a line.');
  act('note.send', who('other'), 'You have not said how it ends. Add a line.');
};
rules['cross_it_off'] = function (event, facts, act, who) {
  if (!facts('both_say_done')) return;
  act('note.close', who('writer'), event[1]);
  act('note.close', who('other'), event[1]);
};
rules['front_page'] = function (event, facts, act, who) {
  act('screen.button', 'Here is what I think we said', 'terms.written');
  act('screen.button', 'That is what we said', 'terms.agreed');
  act('screen.button', 'Done, cross it off', 'terms.done');
  act('screen.say', 'Short is fine. Say who, what, by when, and how it ends.');
};
rules['let_them_go'] = function (event, facts, act, who) {
  act('access.end', who('leaver'));
  act('data.handover', who('leaver'));
  act('reminder.stop', who('leaver'));
};
rules['give_it_back'] = function (event, facts, act, who) {
  if (!(facts('things_borrowed') >= 1)) return;
  act('return.ask', who('leaver'));
};
rules['say_before_joining'] = function (event, facts, act, who) {
  act('warning.show', who('arriver'));
};
