rules["fill_the_chairs"] = function (event, facts, act, who) {
  var dispute = event[1];
  if (facts("days_open") >= 10) return;
  var called = facts("called"), answered = facts("answered"), passed = facts("passed");
  var silent = facts("silent_days"), last = facts("last_called"), parties = facts("parties");
  var holders = 0;
  for (var i = 0; i < called.length; i++) {
    var p = called[i];
    if (answered.indexOf(p) >= 0) holders++;
    else if (passed.indexOf(p) < 0 && silent[p] < 4) holders++;
  }
  var empty = 3 - holders;
  if (empty <= 0) return;
  var open = function (p) { return parties.indexOf(p) < 0 && called.indexOf(p) < 0; };
  var rank = function (list) {
    var drawn = draw(list.filter(open));
    var keyed = drawn.map(function (p, idx) {
      return { p: p, idx: idx, days: last[p] === undefined ? Infinity : last[p] };
    });
    keyed.sort(function (a, b) {
      if (a.days !== b.days) return a.days > b.days ? -1 : 1;
      return a.idx - b.idx;
    });
    return keyed.map(function (k) { return k.p; });
  };
  var chosen = rank(facts("members")).concat(rank(facts("neighbours"))).slice(0, empty);
  if (chosen.length) act("witness.call", chosen, dispute, 'It came round to you, nobody picked you. How do these words read to you? Say what you hear, not who is right. You can pass.');
};

rules["let_the_silent_go"] = function (event, facts, act, who) {
  var answered = facts("answered"), passed = facts("passed"), silent = facts("silent_days");
  var gone = facts("called").filter(function (p) {
    return answered.indexOf(p) < 0 && passed.indexOf(p) < 0 && silent[p] >= 4;
  });
  if (gone.length) act("witness.excuse", gone, event[1]);
};

rules["enough_heard"] = function (event, facts, act, who) {
  var called = facts("called"), answered = facts("answered"), passed = facts("passed");
  var silent = facts("silent_days"), parties = facts("parties");
  var waiting = called.filter(function (p) {
    return answered.indexOf(p) < 0 && passed.indexOf(p) < 0 && silent[p] < 4;
  });
  var callable = facts("members").concat(facts("neighbours")).filter(function (p) {
    return parties.indexOf(p) < 0 && called.indexOf(p) < 0;
  });
  var enough = answered.length >= 3 || facts("days_open") >= 10 || (waiting.length === 0 && callable.length === 0);
  if (enough) act("hearing.close", event[1]);
};

rules["now_a_better_sentence"] = function (event, facts, act, who) {
  act("wording.invite", who("members"), event[1]);
};

rules["front_page"] = function (event, facts, act, who) {
  act("screen.say", 'If you\'re called, say how the words read to you. You can pass, and nobody will ask why. This page won\'t name you, but the signed record can show it to someone who digs.');
  act("screen.say", 'This is for the words in our rules. If a person is hurt, ring them.');
};
