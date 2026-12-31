rules.fill_the_chairs = function (event, facts, act, who) {
  const dispute = event[1];
  const called = facts('called');
  const answered = facts('answered');
  const passed = facts('passed');
  const gone = facts('gone');
  const silent = facts('silent_days');
  const voters = facts('voters');
  const hereBefore = facts('here_before');
  const parties = facts('parties');
  const heardBefore = facts('heard_before');
  const lastCalled = facts('last_called');
  const daysOpen = facts('days_open');
  if (daysOpen >= 10) return;
  const held = answered.slice();
  for (const p of called) {
    if (answered.includes(p) || passed.includes(p) || gone.includes(p)) continue;
    if ((silent[p] || 0) < 4) held.push(p);
  }
  const need = Math.max(0, 3 - held.length);
  if (need === 0) return;
  const eligible = voters.filter(p => hereBefore.includes(p) && !parties.includes(p) && !called.includes(p));
  const tier1 = draw(eligible.filter(p => heardBefore.includes(p)));
  const rest = eligible.filter(p => !heardBefore.includes(p));
  const tier2 = draw(rest.filter(p => lastCalled[p] === undefined || lastCalled[p] >= 14));
  const rest3 = rest.filter(p => lastCalled[p] !== undefined && lastCalled[p] < 14);
  const days = [...new Set(rest3.map(p => lastCalled[p]))].sort((a, b) => b - a);
  const tier3 = [];
  for (const d of days) tier3.push(...draw(rest3.filter(p => lastCalled[p] === d)));
  const chosen = [...tier1, ...tier2, ...tier3].slice(0, need);
  if (chosen.length > 0) act('witness.call', chosen, dispute, "Nobody picked you, it was drawn by rule. How do these words read to you? Say what you hear, not who is right. You can pass, and four days without an answer counts as a pass.");
};

rules.let_the_silent_go = function (event, facts, act, who) {
  const dispute = event[1];
  const called = facts('called');
  const answered = facts('answered');
  const passed = facts('passed');
  const gone = facts('gone');
  const silent = facts('silent_days');
  const excused = called.filter(p => !answered.includes(p) && !passed.includes(p) && !gone.includes(p) && (silent[p] || 0) >= 4);
  if (excused.length > 0) act('witness.excuse', excused, dispute);
};

rules.enough_heard = function (event, facts, act, who) {
  const dispute = event[1];
  const called = facts('called');
  const answered = facts('answered');
  const passed = facts('passed');
  const gone = facts('gone');
  const silent = facts('silent_days');
  const voters = facts('voters');
  const hereBefore = facts('here_before');
  const parties = facts('parties');
  const daysOpen = facts('days_open');
  const waiting = called.filter(p => !answered.includes(p) && !passed.includes(p) && !gone.includes(p) && (silent[p] || 0) < 4);
  const canCallNobody = daysOpen >= 10 || !voters.some(p => hereBefore.includes(p) && !parties.includes(p) && !called.includes(p));
  const enough = answered.length >= 3 || (waiting.length === 0 && canCallNobody);
  if (enough) act('hearing.close', dispute);
};

rules.now_a_better_sentence = function (event, facts, act, who) {
  act('wording.invite', who('members'), event[1]);
};

rules.front_page = function (event, facts, act, who) {
  act('screen.say', `If you're called, say how the words read to you. You can pass, and nobody will ask why. This page won't name you, but the signed record can show it to someone who digs.`);
  act('screen.say', `This is for the words in our rules. If a person is hurt, ring them.`);
};
