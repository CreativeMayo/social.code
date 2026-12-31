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
  act("warning.show", who("arriver"), "Before you join: leaving is one step and clears your own machine. But what you sign here is copied to other people's machines, and those copies do not come back.");
};
rules["door_sign"] = function (event, facts, act, who) {
  act("screen.say", "You can leave any of this in one step. Nobody will ask you why.");
};
