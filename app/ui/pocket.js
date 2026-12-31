// One question, a few big buttons, nothing else. It shows no count of what is
// waiting and never makes a sound unless you ask it to.
"use strict";
const say = document.getElementById("say"), box = document.getElementById("buttons");
let id = "", aloud = false, timer;
const button = (text, press, quiet) => { const b = document.createElement("button"); b.textContent = text; if (quiet) b.className = "quiet"; b.addEventListener("click", press); return b; };
const speak = text => { speechSynthesis.cancel(); speechSynthesis.speak(new SpeechSynthesisUtterance(text)); };

async function talk(heard, more) {
  clearTimeout(timer);
  let t;
  try {
    const r = await fetch("talk", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ id: heard ? id : "", heard, more }) });
    if (!r.ok) throw new Error((await r.text()).trim());
    t = await r.json();
  } catch (e) { say.textContent = e.message === "Failed to fetch" ? "Your computer is out of reach." : e.message; box.replaceChildren(button("Try again", () => talk(""))); return; }
  id = t.id || "";
  const plain = t.buttons.length > 1 ? t.say.split(" One: ")[0] : t.say.replace(/ Or say skip(, or more)?\.$/, "");
  say.textContent = plain;
  if (aloud) speak(t.say);
  const row = document.createElement("div"); row.className = "row";
  if (t.done) { row.append(button("Ask me something anyway", () => talk("", true), true)); box.replaceChildren(row); timer = setTimeout(() => talk(""), 60000); return; }
  const signing = t.buttons[0] === "sign it", own = (t.buttons.length === 1 || signing) && document.createElement("textarea");
  if (signing) { own.setAttribute("aria-label", "Why, in your own words"); box.replaceChildren(own, button("Sign it", async () => { if (own.value.trim()) await talk(own.value); else talk("sign it"); }), button("Start again", () => talk("start again"), true)); return; }
  if (own) { own.setAttribute("aria-label", "In your own words"); box.replaceChildren(own, button("Say it", () => own.value.trim() && talk(own.value))); }
  else box.replaceChildren(...t.buttons.slice(0, -1).map((b, i) => button(b, () => talk(String(i + 1)))));
  row.append(button("Skip", () => talk("skip"), true), button("Why me?", () => talk("why"), true), t.more ? button("More", () => talk("more"), true) : "");
  if ("speechSynthesis" in window) row.append(button(aloud ? "Quiet" : "Read it out", () => { aloud = !aloud; if (aloud) speak(t.say); else speechSynthesis.cancel(); }, true));
  box.append(row);
}
talk("");
