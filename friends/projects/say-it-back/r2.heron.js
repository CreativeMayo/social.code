rules['both_sides'] = function (event, facts, act, who) {
  act('sayback.invite', who('proposer'), event[1]);
  act('sayback.invite', who('objector'), event[1]);
};

rules['keep_the_record'] = function (event, facts, act, who) {
  if (facts('agreed_heard')) return;
  act('note.keep', who('members'), event[1]);
};

rules['what_does_that_mean'] = function (event, facts, act, who) {
  act('answer.invite', who('members'));
};

rules['front_page'] = function (event, facts, act, who) {
  act('screen.button', 'What does that mean?', 'meaning.asked');
  act('screen.say', 'Say their side back before you give your own.');
};

rules['fill_the_chairs'] = function (event, facts, act, who) {
  var days = facts('days_open');
  if (days >= 10) return;
  var called = facts('called'), answered = facts('answered'), passed = facts('passed'), gone = facts('gone');
  var silent = facts('silent_days'), last = facts('last_called'), parties = facts('parties');
  var members = facts('members'), neighbours = facts('neighbours');
  var holders = called.filter(function (p) {
    return answered.indexOf(p) >= 0 || (passed.indexOf(p) < 0 && gone.indexOf(p) < 0 && silent[p] < 4);
  });
  var need = 3 - holders.length;
  if (need <= 0) return;
  var barred = function (p) { return called.indexOf(p) >= 0 || parties.indexOf(p) >= 0; };
  var longest = function (list) {
    return list.map(function (p, i) {
      return { p: p, i: i, ago: (p in last) ? last[p] : Infinity };
    }).sort(function (a, b) {
      return a.ago === b.ago ? a.i - b.i : (a.ago < b.ago ? 1 : -1);
    }).map(function (x) { return x.p; });
  };
  var mem = longest(draw(members.filter(function (p) { return !barred(p); })));
  var nei = longest(draw(neighbours.filter(function (p) { return !barred(p) && members.indexOf(p) < 0; })));
  var chosen = mem.concat(nei).slice(0, need);
  if (chosen.length) act('witness.call', chosen, event[1], 'It came round to you, nobody picked you. How do these words read to you? Say what you hear, not who is right. You can pass.');
};

rules['let_the_silent_go'] = function (event, facts, act, who) {
  var answered = facts('answered'), passed = facts('passed'), silent = facts('silent_days');
  var excused = facts('called').filter(function (p) {
    return answered.indexOf(p) < 0 && passed.indexOf(p) < 0 && silent[p] >= 4;
  });
  if (excused.length) act('witness.excuse', excused, event[1]);
};

rules['enough_heard'] = function (event, facts, act, who) {
  var answered = facts('answered'), passed = facts('passed'), gone = facts('gone'), called = facts('called');
  var silent = facts('silent_days'), parties = facts('parties'), days = facts('days_open');
  var waiting = called.filter(function (p) {
    return answered.indexOf(p) < 0 && passed.indexOf(p) < 0 && gone.indexOf(p) < 0 && silent[p] < 4;
  });
  var callable = facts('members').concat(facts('neighbours')).filter(function (p) {
    return parties.indexOf(p) < 0 && called.indexOf(p) < 0;
  });
  if (answered.length >= 3 || days >= 10 || (waiting.length === 0 && callable.length === 0)) act('hearing.close', event[1]);
};
