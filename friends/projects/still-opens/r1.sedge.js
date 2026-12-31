rules["bring_it"] = function (event, facts, act, who) {
  act("bench.offer", who("fixer"), event[1]);
};

rules["who_was_in_here"] = function (event, facts, act, who) {
  if (!facts("opened_before")) return;
  act("note.ask", who("bringer"), "What did the last one do in here? Tell us before we open it.");
};

rules["leave_a_note"] = function (event, facts, act, who) {
  act("note.keep", who("bringer"), event[1]);
};

rules["front_page"] = function (event, facts, act, who) {
  act("screen.button", "I've got a broken thing", "thing.brought");
  act("screen.button", "It's closed again", "thing.closed");
  act("screen.say", "Afternoons. If it can't be fixed we can still look inside.");
};
