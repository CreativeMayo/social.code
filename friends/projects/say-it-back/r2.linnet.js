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
  var members = facts('members'), neighbours = facts('neighbours'), parties = facts('parties');
  var called = facts('called'), answered = facts('answered'), passed = facts('passed');
  var gone = facts('gone'), silent = facts('silent_days'), last = facts('last_called'), open = facts('days_open');
  if (open >= 10) return;
  var holders = called.filter(function (p) {
    if (answered.indexOf(p) >= 0) return true;
    return passed.indexOf(p) < 0 && silent[p] < 4;
  });
  var need = 3 - holders.length;
  if (need <= 0) return;
  var barred = parties.concat(called, gone);
  function rank(p) { return Object.prototype.hasOwnProperty.call(last, p) ? last[p] : Infinity; }
  function order(list) {
    var pool = list.filter(function (p) { return barred.indexOf(p) < 0; });
    var drawn = draw(pool).slice();
    return drawn.sort(function (a, b) {
      var ra = rank(a), rb = rank(b);
      if (ra === rb) return 0;
      return ra < rb ? 1 : -1;
    });
  }
  var chosen = order(members).slice(0, need);
  if (chosen.length < need) {
    var extra = order(neighbours.filter(function (p) { return members.indexOf(p) < 0; }));
    chosen = chosen.concat(extra.slice(0, need - chosen.length));
  }
  if (chosen.length > 0) act('witness.call', chosen, event[1], 'It came round to you, nobody picked you. How do these words read to you? Say what you hear, not who is right. You can pass.');
};

rules['let_the_silent_go'] = function (event, facts, act, who) {
  var called = facts('called'), answered = facts('answered'), passed = facts('passed'), silent = facts('silent_days');
  var quiet = called.filter(function (p) {
    return answered.indexOf(p) < 0 && passed.indexOf(p) < 0 && silent[p] >= 4;
  });
  if (quiet.length > 0) act('witness.excuse', quiet, event[1]);
};

rules['enough_heard'] = function (event, facts, act, who) {
  var members = facts('members'), neighbours = facts('neighbours'), parties = facts('parties');
  var called = facts('called'), answered = facts('answered'), passed = facts('passed');
  var gone = facts('gone'), silent = facts('silent_days'), open = facts('days_open');
  var waiting = called.filter(function (p) {
    return answered.indexOf(p) < 0 && passed.indexOf(p) < 0 && silent[p] < 4;
  });
  var barred = parties.concat(called, gone);
  var callable = members.concat(neighbours).filter(function (p) { return barred.indexOf(p) < 0; });
  var enough = answered.length >= 3 || open >= 10 || (waiting.length === 0 && callable.length === 0);
  if (enough) act('hearing.close', event[1]);
};
