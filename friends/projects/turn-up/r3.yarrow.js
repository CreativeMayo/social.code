rules['say_you_are_in'] = function (event, facts, act, who) {
  act('plan.in', who('company'));
};
rules['shove'] = function (event, facts, act, who) {
  if (!(facts('shoves_on') === true && facts('is_out') === false && facts('shoves_had') < 2)) return;
  act('shove.send', who('goer'), `You said you'd be here. Shoes on, I'll see you there.`);
};
rules['name_someone'] = function (event, facts, act, who) {
  act('person.ask', who('arriver'));
};
rules['porch_light'] = function (event, facts, act, who) {
  if (!(facts('named_someone') === true && facts('has_left') === false && facts('already_told') === false && facts('days_quiet') >= facts('days_chosen'))) return;
  act('knock.ask', who('named'));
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
  if (facts('was_cooking') !== true) return;
  act('pot.offer', who('company'));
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
rules['fill_the_chairs'] = function (event, facts, act, who) {
  var dispute = event[1];
  var called = facts('called'), answered = facts('answered'), passed = facts('passed'), gone = facts('gone');
  var silentDays = facts('silent_days'), lastCalled = facts('last_called'), daysOpen = facts('days_open');
  var parties = facts('parties'), members = facts('members'), neighbours = facts('neighbours');
  if (daysOpen >= 10) return;
  var holders = called.filter(function (p) {
    if (gone.indexOf(p) >= 0) return false;
    if (answered.indexOf(p) >= 0) return true;
    return passed.indexOf(p) < 0 && silentDays[p] < 4;
  });
  var need = 3 - holders.length;
  if (need <= 0) return;
  var eligible = function (p) {
    return parties.indexOf(p) < 0 && called.indexOf(p) < 0 && gone.indexOf(p) < 0;
  };
  var key = function (p) {
    return Object.prototype.hasOwnProperty.call(lastCalled, p) ? lastCalled[p] : Infinity;
  };
  var byLot = function (list) {
    var drawn = draw(list.filter(eligible));
    return drawn.slice().sort(function (a, b) {
      var ka = key(a), kb = key(b);
      return ka === kb ? 0 : (ka < kb ? 1 : -1);
    });
  };
  var memberPick = byLot(members);
  var neighbourPick = byLot(neighbours.filter(function (p) { return members.indexOf(p) < 0; }));
  var chosen = memberPick.concat(neighbourPick).slice(0, need);
  if (chosen.length === 0) return;
  act('witness.call', chosen, dispute, `It came round to you, nobody picked you. How do these words read to you? Say what you hear, not who is right. You can pass.`);
};
rules['let_the_silent_go'] = function (event, facts, act, who) {
  var called = facts('called'), answered = facts('answered'), passed = facts('passed'), silentDays = facts('silent_days');
  var silent = called.filter(function (p) {
    return answered.indexOf(p) < 0 && passed.indexOf(p) < 0 && silentDays[p] >= 4;
  });
  if (silent.length === 0) return;
  act('witness.excuse', silent, event[1]);
};
rules['enough_heard'] = function (event, facts, act, who) {
  var called = facts('called'), answered = facts('answered'), passed = facts('passed'), gone = facts('gone');
  var silentDays = facts('silent_days'), daysOpen = facts('days_open'), parties = facts('parties');
  var members = facts('members'), neighbours = facts('neighbours');
  var waitFor = called.filter(function (p) {
    return gone.indexOf(p) < 0 && answered.indexOf(p) < 0 && passed.indexOf(p) < 0 && silentDays[p] < 4;
  });
  var callable = members.concat(neighbours).filter(function (p) {
    return parties.indexOf(p) < 0 && called.indexOf(p) < 0 && gone.indexOf(p) < 0;
  });
  var enough = answered.length >= 3 || daysOpen >= 10 || (waitFor.length === 0 && callable.length === 0);
  if (!enough) return;
  act('hearing.close', event[1]);
};
