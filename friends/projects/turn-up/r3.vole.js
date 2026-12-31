rules['say_you_are_in'] = function (event, facts, act, who) {
  act('plan.in', who('company'));
};
rules['shove'] = function (event, facts, act, who) {
  if (facts('shoves_on') && !facts('is_out') && facts('shoves_had') < 2) {
    act('shove.send', who('goer'), `You said you'd be here. Shoes on, I'll see you there.`);
  }
};
rules['name_someone'] = function (event, facts, act, who) {
  act('person.ask', who('arriver'));
};
rules['porch_light'] = function (event, facts, act, who) {
  if (facts('named_someone') && !facts('has_left') && facts('days_quiet') >= facts('days_chosen') && !facts('already_told')) {
    act('knock.ask', who('named'));
  }
};
rules['front_page'] = function (event, facts, act, who) {
  act('screen.button', `I'm in`, 'going.said');
  act('screen.button', 'Stop my clock for two weeks', 'clock.stopped');
  act('screen.say', `Two shoves at most, then it's quiet. None at all unless you switched them on.`);
};
rules['stop_my_clock'] = function (event, facts, act, who) {
  act('clock.hold', who('stopper'), 14);
};
rules['evening_kit'] = function (event, facts, act, who) {
  act('kit.say', who('goer'), 'Bag by the door the night before.');
};
rules['out_is_out'] = function (event, facts, act, who) {
  act('plan.out', who('company'));
  act('reminder.stop', who('dropper'));
};
rules['morning_after'] = function (event, facts, act, who) {
  act('no.forget', who('company'));
  act('no.forget', who('dropper'));
};
rules['pot_needs_someone'] = function (event, facts, act, who) {
  if (facts('was_cooking')) {
    act('pot.offer', who('company'));
  }
};
rules['let_them_go'] = function (event, facts, act, who) {
  act('access.end', who('leaver'));
  act('data.handover', who('leaver'));
  act('reminder.stop', who('leaver'));
};
rules['give_it_back'] = function (event, facts, act, who) {
  if (facts('things_borrowed') >= 1) {
    act('return.ask', who('leaver'));
  }
};
rules['say_before_joining'] = function (event, facts, act, who) {
  act('warning.show', who('arriver'));
};
rules['fill_the_chairs'] = function (event, facts, act, who) {
  const dispute = event[1];
  if (facts('days_open') >= 10) return;
  const called = facts('called');
  const answered = facts('answered');
  const passed = facts('passed');
  const silent = facts('silent_days');
  const parties = facts('parties');
  const gone = facts('gone');
  const lastCalled = facts('last_called');
  const members = facts('members');
  const neighbours = facts('neighbours');
  const waiting = called.filter(p => !answered.includes(p) && !passed.includes(p) && silent[p] < 4);
  const need = 3 - answered.length - waiting.length;
  if (need <= 0) return;
  const out = new Set(parties.concat(called, gone));
  const rank = list => draw(list.filter(p => !out.has(p)))
    .map((p, i) => ({ p: p, i: i, k: (p in lastCalled) ? lastCalled[p] : Infinity }))
    .sort((a, b) => (a.k === b.k ? a.i - b.i : (b.k > a.k ? 1 : -1)))
    .map(x => x.p);
  const pool = rank(members).concat(rank(neighbours.filter(p => !members.includes(p))));
  const chosen = pool.slice(0, need);
  if (chosen.length > 0) {
    act('witness.call', chosen, dispute, `It came round to you, nobody picked you. How do these words read to you? Say what you hear, not who is right. You can pass.`);
  }
};
rules['let_the_silent_go'] = function (event, facts, act, who) {
  const called = facts('called');
  const answered = facts('answered');
  const passed = facts('passed');
  const silent = facts('silent_days');
  const quiet = called.filter(p => !answered.includes(p) && !passed.includes(p) && silent[p] >= 4);
  if (quiet.length > 0) {
    act('witness.excuse', quiet, event[1]);
  }
};
rules['enough_heard'] = function (event, facts, act, who) {
  const called = facts('called');
  const answered = facts('answered');
  const passed = facts('passed');
  const silent = facts('silent_days');
  const parties = facts('parties');
  const gone = facts('gone');
  const members = facts('members');
  const neighbours = facts('neighbours');
  const waiting = called.filter(p => !answered.includes(p) && !passed.includes(p) && silent[p] < 4);
  const out = new Set(parties.concat(called, gone));
  const callable = members.concat(neighbours).filter(p => !out.has(p));
  if (answered.length >= 3 || facts('days_open') >= 10 || (waiting.length === 0 && callable.length === 0)) {
    act('hearing.close', event[1]);
  }
};
