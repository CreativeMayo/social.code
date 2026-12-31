rules[`say_you_are_in`] = function (event, facts, act, who) { act(`plan.in`, who(`company`)); };
rules[`shove`] = function (event, facts, act, who) { if (facts(`shoves_on`) && !facts(`is_out`) && facts(`shoves_had`) < 2) { act(`shove.send`, who(`goer`), `You said you'd be here. Bag, shoes, I'll see you there.`); } };
rules[`name_someone`] = function (event, facts, act, who) { act(`person.ask`, who(`arriver`)); };
rules[`porch_light`] = function (event, facts, act, who) { if (facts(`named_someone`) && !facts(`has_left`) && facts(`days_quiet`) >= facts(`days_chosen`) && !facts(`already_told`)) { act(`knock.ask`, who(`named`)); } };
rules[`front_page`] = function (event, facts, act, who) { act(`screen.button`, `I'm in`, `going.said`); act(`screen.button`, `Stop my clock for two weeks`, `clock.stopped`); act(`screen.say`, `Two shoves at most, then it's quiet. None at all unless you switched them on.`); };
rules[`stop_my_clock`] = function (event, facts, act, who) { act(`clock.hold`, who(`stopper`), 14); };
rules[`out_is_out`] = function (event, facts, act, who) { act(`plan.out`, who(`company`)); act(`reminder.stop`, who(`dropper`)); };
rules[`morning_after`] = function (event, facts, act, who) { act(`no.forget`, who(`company`)); act(`no.forget`, who(`dropper`)); };
rules[`pot_needs_someone`] = function (event, facts, act, who) { if (facts(`was_cooking`)) { act(`pot.offer`, who(`company`)); } };
rules[`let_them_go`] = function (event, facts, act, who) { act(`access.end`, who(`leaver`)); act(`data.handover`, who(`leaver`)); act(`reminder.stop`, who(`leaver`)); };
rules[`give_it_back`] = function (event, facts, act, who) { if (facts(`things_borrowed`) >= 1) { act(`return.ask`, who(`leaver`)); } };
rules[`say_before_joining`] = function (event, facts, act, who) { act(`warning.show`, who(`arriver`)); };
rules[`fill_the_chairs`] = function (event, facts, act, who) {
  const has = (o, k) => Object.prototype.hasOwnProperty.call(o, k);
  const called = facts(`called`), answered = facts(`answered`), passed = facts(`passed`), parties = facts(`parties`), members = facts(`members`), neighbours = facts(`neighbours`), silent = facts(`silent_days`), last = facts(`last_called`);
  if (facts(`days_open`) >= 10) { return; }
  let holders = 0;
  for (const p of called) { if (answered.includes(p)) { holders++; } else if (!passed.includes(p) && has(silent, p) && silent[p] < 4) { holders++; } }
  const need = 3 - holders;
  if (need <= 0) { return; }
  const free = p => !parties.includes(p) && !called.includes(p);
  const rank = p => (has(last, p) ? -last[p] : -Infinity);
  const order = list => draw(list).map((p, i) => ({ p: p, i: i })).sort((a, b) => { const ra = rank(a.p), rb = rank(b.p); if (ra !== rb) { return ra < rb ? -1 : 1; } return a.i - b.i; }).map(x => x.p);
  const mem = order(members.filter(free));
  const nb = order(neighbours.filter(p => !members.includes(p) && free(p)));
  const chosen = mem.concat(nb).slice(0, need);
  if (chosen.length > 0) { act(`witness.call`, chosen, event[1], `It came round to you, nobody picked you. How do these words read to you? Say what you hear, not who is right. You can pass.`); }
};
rules[`let_the_silent_go`] = function (event, facts, act, who) {
  const answered = facts(`answered`), passed = facts(`passed`), sd = facts(`silent_days`);
  const silent = facts(`called`).filter(p => !answered.includes(p) && !passed.includes(p) && Object.prototype.hasOwnProperty.call(sd, p) && sd[p] >= 4);
  if (silent.length > 0) { act(`witness.excuse`, silent, event[1]); }
};
rules[`enough_heard`] = function (event, facts, act, who) {
  const called = facts(`called`), answered = facts(`answered`), passed = facts(`passed`), parties = facts(`parties`), sd = facts(`silent_days`);
  const waiting = called.filter(p => !answered.includes(p) && !passed.includes(p) && Object.prototype.hasOwnProperty.call(sd, p) && sd[p] < 4);
  const callable = facts(`members`).concat(facts(`neighbours`)).filter(p => !parties.includes(p) && !called.includes(p));
  if (answered.length >= 3 || facts(`days_open`) >= 10 || (waiting.length === 0 && callable.length === 0)) { act(`hearing.close`, event[1]); }
};
