rules["fill_the_chairs"] = function (event, facts, act, who) {
  const dispute = event[1];
  const voters = facts('voters');
  const hereBefore = facts('here_before');
  const parties = facts('parties');
  const called = facts('called');
  const answered = facts('answered');
  const passed = facts('passed');
  const gone = facts('gone');
  const heardBefore = facts('heard_before');
  const lastCalled = facts('last_called');
  const silentDays = facts('silent_days');
  const daysOpen = facts('days_open');
  if (daysOpen >= 10) return;
  const waiting = called.filter(p => !answered.includes(p) && !passed.includes(p) && !gone.includes(p) && silentDays[p] < 4);
  const held = new Set([...answered, ...waiting]).size;
  const empty = 3 - held;
  if (empty <= 0) return;
  const candidates = voters.filter(p => hereBefore.includes(p) && !parties.includes(p) && !called.includes(p));
  const firstLot = candidates.filter(p => heardBefore.includes(p) || lastCalled[p] === undefined || lastCalled[p] >= 14);
  const rest = candidates.filter(p => !firstLot.includes(p));
  const restOrder = draw(rest).sort((a, b) => lastCalled[b] - lastCalled[a]);
  const order = draw(firstLot).concat(restOrder);
  const chosen = order.slice(0, empty);
  if (chosen.length) act('witness.call', chosen, dispute);
};

rules["let_the_silent_go"] = function (event, facts, act, who) {
  const dispute = event[1];
  const called = facts('called');
  const answered = facts('answered');
  const passed = facts('passed');
  const gone = facts('gone');
  const silentDays = facts('silent_days');
  const silent = called.filter(p => !answered.includes(p) && !passed.includes(p) && !gone.includes(p) && silentDays[p] >= 4);
  if (silent.length) act('witness.excuse', silent, dispute);
};

rules["enough_heard"] = function (event, facts, act, who) {
  const dispute = event[1];
  const voters = facts('voters');
  const hereBefore = facts('here_before');
  const parties = facts('parties');
  const called = facts('called');
  const answered = facts('answered');
  const passed = facts('passed');
  const gone = facts('gone');
  const silentDays = facts('silent_days');
  const daysOpen = facts('days_open');
  const waiting = called.filter(p => !answered.includes(p) && !passed.includes(p) && !gone.includes(p) && silentDays[p] < 4);
  const canCallNobody = daysOpen >= 10 || voters.every(p => !hereBefore.includes(p) || parties.includes(p) || called.includes(p));
  if (answered.length >= 3 || (waiting.length === 0 && canCallNobody)) act('hearing.close', dispute);
};

rules["now_a_better_sentence"] = function (event, facts, act, who) {
  const members = who('members');
  if (members.length) act('wording.invite', members, event[1]);
};

rules["front_page"] = function (event, facts, act, who) {
  act('screen.say', `If you're called, say how the words read to you. You can pass, and nobody will ask why. This page won't name you, but the signed record can show it to someone who digs.`);
  act('screen.say', `This is for the words in our rules. If a person is hurt, ring them.`);
};
