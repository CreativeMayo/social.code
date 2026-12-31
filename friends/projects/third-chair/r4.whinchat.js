rules["fill_the_chairs"] = function (event, facts, act, who) {
  var dispute = event[1];
  if (facts('days_open') >= 10) return;
  var called = facts('called');
  var answered = facts('answered');
  var passed = facts('passed');
  var gone = facts('gone');
  var silent = facts('silent_days');
  var voters = facts('voters');
  var hereBefore = facts('here_before');
  var parties = facts('parties');
  var heardBefore = facts('heard_before');
  var lastCalled = facts('last_called');
  var held = {};
  answered.forEach(function (p) { held[p] = true; });
  called.forEach(function (p) {
    if (answered.indexOf(p) >= 0 || passed.indexOf(p) >= 0 || gone.indexOf(p) >= 0) return;
    if (silent[p] < 4) held[p] = true;
  });
  var need = 3 - Object.keys(held).length;
  if (need <= 0) return;
  var eligible = voters.filter(function (p) {
    return hereBefore.indexOf(p) >= 0 && parties.indexOf(p) < 0 && called.indexOf(p) < 0 && gone.indexOf(p) < 0;
  });
  if (eligible.length === 0) return;
  var drawn = draw(eligible);
  var first = drawn.filter(function (p) {
    return heardBefore.indexOf(p) >= 0 || lastCalled[p] === undefined || lastCalled[p] >= 14;
  });
  var rest = drawn.filter(function (p) { return first.indexOf(p) < 0; });
  var order = rest.map(function (p, i) { return { p: p, i: i }; });
  order.sort(function (a, b) { return (lastCalled[b.p] - lastCalled[a.p]) || (a.i - b.i); });
  var chosen = first.concat(order.map(function (o) { return o.p; })).slice(0, need);
  if (chosen.length) act('witness.call', chosen, dispute);
};
rules["let_the_silent_go"] = function (event, facts, act, who) {
  var dispute = event[1];
  var called = facts('called');
  var answered = facts('answered');
  var passed = facts('passed');
  var gone = facts('gone');
  var silent = facts('silent_days');
  var out = called.filter(function (p) {
    return answered.indexOf(p) < 0 && passed.indexOf(p) < 0 && gone.indexOf(p) < 0 && silent[p] >= 4;
  });
  if (out.length) act('witness.excuse', out, dispute);
};
rules["enough_heard"] = function (event, facts, act, who) {
  var dispute = event[1];
  var daysOpen = facts('days_open');
  var called = facts('called');
  var answered = facts('answered');
  var passed = facts('passed');
  var gone = facts('gone');
  var silent = facts('silent_days');
  var voters = facts('voters');
  var hereBefore = facts('here_before');
  var parties = facts('parties');
  var held = {};
  called.forEach(function (p) {
    if (answered.indexOf(p) >= 0 || passed.indexOf(p) >= 0 || gone.indexOf(p) >= 0) return;
    if (silent[p] < 4) held[p] = true;
  });
  var eligible = voters.filter(function (p) {
    return hereBefore.indexOf(p) >= 0 && parties.indexOf(p) < 0 && called.indexOf(p) < 0 && gone.indexOf(p) < 0;
  });
  var waitingForNobody = Object.keys(held).length === 0;
  var cannotCall = daysOpen >= 10 || eligible.length === 0;
  if (waitingForNobody && (answered.length >= 3 || cannotCall)) act('hearing.close', dispute);
};
rules["now_a_better_sentence"] = function (event, facts, act, who) {
  var dispute = event[1];
  var members = facts('members');
  if (members.length) act('wording.invite', members, dispute);
};
rules["front_page"] = function (event, facts, act, who) {
  act('screen.say', `If you're called, say how the words read to you. You can pass, and nobody will ask why. This page won't name you, but the signed record can show it to someone who digs.`);
  act('screen.say', `This is for the words in our rules. If a person is hurt, ring them.`);
};
