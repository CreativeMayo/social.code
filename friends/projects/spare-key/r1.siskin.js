rules["who_has_it"] = function (event, facts, act, who) {
  var tool = event[1], due_back = event[2];
  act("note.keep", who("owner"), tool, due_back);
  act("note.keep", who("borrower"), tool, due_back);
};
rules["one_nudge"] = function (event, facts, act, who) {
  var tool = event[1];
  if (facts("days_late") > 0 && facts("borrower_reminders") === 0) {
    act("reminder.send", who("borrower"), tool);
  }
};
rules["go_and_get_it"] = function (event, facts, act, who) {
  var tool = event[1];
  if (facts("days_late") > 0 && facts("borrower_reminders") >= 1 && facts("owner_reminders") === 0) {
    act("reminder.send", who("owner"), tool);
  }
};
rules["say_so_and_we_mend_it"] = function (event, facts, act, who) {
  var tool = event[1];
  act("mend.invite", who("owner"), tool);
  act("mend.invite", who("borrower"), tool);
};
rules["front_page"] = function (event, facts, act, who) {
  act("screen.button", "I've lent something", "tool.lent");
  act("screen.button", "It's late", "tool.late");
  act("screen.button", "It's broken", "tool.broken");
  act("screen.say", "If you broke it, say so and we'll mend it.");
};
rules["let_them_go"] = function (event, facts, act, who) {
  act("access.end", who("leaver"));
  act("data.handover", who("leaver"));
  act("reminder.stop", who("leaver"));
};
rules["give_it_back"] = function (event, facts, act, who) {
  if (facts("things_borrowed") >= 1) {
    act("return.ask", who("leaver"));
  }
};
rules["say_before_joining"] = function (event, facts, act, who) {
  act("warning.show", who("arriver"));
};
