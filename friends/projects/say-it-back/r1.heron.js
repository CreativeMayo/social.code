rules['both_sides'] = function (event, facts, act, who) {
  act('sayback.invite', who('proposer'), event[1]);
  act('sayback.invite', who('objector'), event[1]);
};

rules['keep_the_record'] = function (event, facts, act, who) {
  if (facts('agreed_heard') === true) return;
  act('note.keep', who('members'), event[1]);
};

rules['what_does_that_mean'] = function (event, facts, act, who) {
  act('answer.invite', who('members'));
};

rules['front_page'] = function (event, facts, act, who) {
  act('screen.button', 'What does that mean?', 'meaning.asked');
  act('screen.say', 'Say their side back before you give your own.');
};
