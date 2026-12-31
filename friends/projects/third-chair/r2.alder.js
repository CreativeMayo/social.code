rules["fill_the_chairs"] = function (event, facts, act, who) {
var dispute = event[1];
var members = facts("members"), neighbours = facts("neighbours"), parties = facts("parties");
var called = facts("called"), answered = facts("answered"), passed = facts("passed");
var silent = facts("silent_days"), lastCalled = facts("last_called"), daysOpen = facts("days_open");
if (daysOpen >= 10) return;
var holders = 0;
called.forEach(function (p) {
  if (answered.indexOf(p) >= 0) holders++;
  else if (passed.indexOf(p) < 0 && silent[p] < 4) holders++;
});
var empty = 3 - holders;
if (empty <= 0) return;
var open = function (p) { return parties.indexOf(p) < 0 && called.indexOf(p) < 0; };
var key = function (p) { return (p in lastCalled) ? -lastCalled[p] : -Infinity; };
var order = function (list) {
  return draw(list.filter(open)).slice().sort(function (a, b) {
    var ka = key(a), kb = key(b);
    return ka < kb ? -1 : (ka > kb ? 1 : 0);
  });
};
var chosen = order(members).concat(order(neighbours)).slice(0, empty);
if (chosen.length === 0) return;
act("witness.call", chosen, dispute, "It came round to you, nobody picked you. How do these words read to you? Say what you hear, not who is right. You can pass.");
};

rules["let_the_silent_go"] = function (event, facts, act, who) {
var dispute = event[1];
var called = facts("called"), answered = facts("answered"), passed = facts("passed"), silent = facts("silent_days");
var gone = called.filter(function (p) {
  return answered.indexOf(p) < 0 && passed.indexOf(p) < 0 && silent[p] >= 4;
});
if (gone.length === 0) return;
act("witness.excuse", gone, dispute);
};

rules["enough_heard"] = function (event, facts, act, who) {
var dispute = event[1];
var members = facts("members"), neighbours = facts("neighbours"), parties = facts("parties");
var called = facts("called"), answered = facts("answered"), passed = facts("passed");
var silent = facts("silent_days"), daysOpen = facts("days_open");
var waiting = called.filter(function (p) {
  return answered.indexOf(p) < 0 && passed.indexOf(p) < 0 && silent[p] < 4;
});
var callable = members.concat(neighbours).filter(function (p) {
  return parties.indexOf(p) < 0 && called.indexOf(p) < 0;
});
var enough = answered.length >= 3 || daysOpen >= 10 || (waiting.length === 0 && callable.length === 0);
if (!enough) return;
act("hearing.close", dispute);
};

rules["now_a_better_sentence"] = function (event, facts, act, who) {
var dispute = event[1];
act("wording.invite", who("members"), dispute);
};

rules["front_page"] = function (event, facts, act, who) {
act("screen.say", "If you're called, say how the words read to you. You can pass, and nobody will ask why. This page won't name you, but the signed record can show it to someone who digs.");
act("screen.say", "This is for the words in our rules. If a person is hurt, ring them.");
};
