rules["fill_the_chairs"] = function (event, facts, act, who) {
  var called = facts('called'), answered = facts('answered'), passed = facts('passed'), gone = facts('gone'), silent = facts('silent_days'), parties = facts('parties'), herebefore = facts('here_before'), voters = facts('voters'), heardBefore = facts('heard_before'), lastCalled = facts('last_called'), days = facts('days_open');
  var held = answered.slice();
  called.forEach(function (p) {
    if (answered.indexOf(p) < 0 && passed.indexOf(p) < 0 && gone.indexOf(p) < 0 && (silent[p] || 0) < 4 && held.indexOf(p) < 0) held.push(p);
  });
  if (days >= 10) return;
  var need = 3 - held.length;
  if (need <= 0) return;
  var eligible = voters.filter(function (p) { return herebefore.indexOf(p) >= 0 && parties.indexOf(p) < 0 && called.indexOf(p) < 0; });
  var first = draw(eligible.filter(function (p) { return heardBefore.indexOf(p) >= 0; }));
  var rest = eligible.filter(function (p) { return heardBefore.indexOf(p) < 0; });
  var second = draw(rest.filter(function (p) { return !(p in lastCalled) || lastCalled[p] >= 14; }));
  var third = draw(rest.filter(function (p) { return (p in lastCalled) && lastCalled[p] < 14; }));
  third.sort(function (a, b) { return lastCalled[b] - lastCalled[a]; });
  var chosen = first.concat(second, third).slice(0, need);
  if (chosen.length === 0) return;
  act('witness.call', chosen, event[1], 'Nobody picked you, it was drawn by rule. How do these words read to you? Say what you hear, not who is right. You can pass, and four days without an answer counts as a pass.');
};
rules["let_the_silent_go"] = function (event, facts, act, who) {
  var called = facts('called'), answered = facts('answered'), passed = facts('passed'), gone = facts('gone'), silent = facts('silent_days');
  var quiet = called.filter(function (p) { return answered.indexOf(p) < 0 && passed.indexOf(p) < 0 && gone.indexOf(p) < 0 && (silent[p] || 0) >= 4; });
  if (quiet.length === 0) return;
  act('witness.excuse', quiet, event[1]);
};
rules["enough_heard"] = function (event, facts, act, who) {
  var called = facts('called'), answered = facts('answered'), passed = facts('passed'), gone = facts('gone'), silent = facts('silent_days'), parties = facts('parties'), herebefore = facts('here_before'), voters = facts('voters'), days = facts('days_open');
  var eligible = voters.filter(function (p) { return herebefore.indexOf(p) >= 0 && parties.indexOf(p) < 0 && called.indexOf(p) < 0; });
  var waiting = called.filter(function (p) { return answered.indexOf(p) < 0 && passed.indexOf(p) < 0 && gone.indexOf(p) < 0 && (silent[p] || 0) < 4; });
  var canCallNobody = days >= 10 || eligible.length === 0;
  if (answered.length >= 3 || (waiting.length === 0 && canCallNobody)) act('hearing.close', event[1]);
};
rules["now_a_better_sentence"] = function (event, facts, act, who) {
  act('wording.invite', who('members'), event[1]);
};
rules["front_page"] = function (event, facts, act, who) {
  act('screen.say', "If you're called, say how the words read to you. You can pass, and nobody will ask why. This page won't name you, but the signed record can show it to someone who digs.");
  act('screen.say', 'This is for the words in our rules. If a person is hurt, ring them.');
};
