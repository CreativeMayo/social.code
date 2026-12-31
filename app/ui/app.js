// The app. Everything it shows comes from this machine.
"use strict";
{
  const page = document.getElementById("page"), drawer = document.getElementById("drawer"), said = document.getElementById("said"), who = document.getElementById("who");
  let state, as = "", shown = "", hush;
  const app = { get state() { return state; }, post, say, load, open: openProject };

  function say(text, bad) { said.textContent = text; said.className = "on" + (bad ? " bad" : ""); clearTimeout(hush); hush = setTimeout(() => { said.className = ""; }, bad ? 7000 : 4000); }
  async function post(body) {
    const r = await fetch("/api/do", { method: "POST", headers: { "Content-Type": "application/json", "X-Social": "1" }, body: JSON.stringify({ as, ...body }) });
    if (!r.ok) throw new Error((await r.text()).trim());
    return r.json();
  }
  const act = async (body, done) => { try { await post(body); say(done); await load(); render(); return true; } catch (e) { say(e.message, true); return false; } };
  async function load() {
    state = await (await fetch("/api/state?as=" + encodeURIComponent(as))).json();
    if (state.me) as = state.me.name;
    who.replaceChildren(...state.characters.map(c => h("option", { value: c, selected: c === as }, c)), h("option", { value: "" }, "Another character…"));
    who.hidden = !state.me;
  }
  const stamp = () => JSON.stringify([state.heads, state.ask?.id, state.manners?.hushed, state.mine.map(m => [m.id, m.answers.length]), state.ledger.length, state.machine.links, location.hash]);
  const name = id => person(state, id), names = t => namedText(state, t);
  const inside = p => state.me && p.members.some(m => m.id === state.me.id);

  function render() {
    const tab = (location.hash || "#today").slice(1), was = scrollY;
    document.querySelectorAll("nav a").forEach(a => a.classList.toggle("on", a.hash === "#" + tab));
    page.replaceChildren(); shown = stamp();
    if (!state.me) return welcome();
    ({ today, workshop: () => workshopPage(page, app), network: () => networkPage(page, state, openProject), yourself }[tab] || today)();
    scrollTo(0, was);
  }

  function welcome() {
    const n = h("input", { id: "name", maxlength: 40, autocomplete: "off" }), a = h("input", { id: "about" });
    document.querySelector("nav").hidden = true;
    page.append(h("div", { class: "cols" }, h("div", {}, h("h1", {}, "Who are you, here?"),
      h("p", {}, "Pick a name for a character. It can be your own, or one you only use here. You can make more later, and nobody is told which belong to the same person."),
      h("form", { onsubmit: async e => { e.preventDefault(); as = ""; if (await act({ do: "character", name: n.value, about: a.value }, "Hello, " + n.value + ".")) { document.querySelector("nav").hidden = false; as = n.value.trim(); location.hash = "#yourself"; await load(); render(); } } },
        h("label", { for: "name" }, "Name"), n, h("label", { for: "about" }, "One line about you ", h("small", {}, "public, and you can leave it empty")), a, h("p", { style: { "margin-top": "18px" } }, h("button", { id: "start" }, "Start"))),
      h("h2", {}, "Before you do"),
      h("p", {}, "Your signing key and your private ledger are made on this machine and stay on it."),
      h("p", {}, "What you sign in public is copied to other people’s machines. You can leave in one step whenever you like, and that clears this machine, but those copies do not come back.")),
      h("div", {}, state.network.order.length ? drawMap(state, state.network.now, () => {}) : null)));
  }

  // Today: what is here for you, and the front page the projects' own rules have made.
  function today() {
    const c = colours(state.network), net = state.network, mine = state.mine;
    const waiting = mine.filter(m => m.for_me.length && !m.answers.some(a => a.from === state.me.id)), rest = mine.filter(m => !waiting.includes(m));
    const votes = net.order.flatMap(n => net.projects[n].proposals.filter(p => p.state === "open" && inside(net.projects[n])));
    const by = {};
    for (const s of state.screen) (by[s.project] ??= []).push(s);
    const left = h("div", {}, h("h1", {}, `Hello, ${state.me.name}`), asking(),
      waiting.length ? waiting.map(m => letter(m, true)) : null,
      votes.length ? [h("h2", {}, "Being decided"), votes.map(p => proposal(p))] : null,
      rest.length ? h("details", {}, h("summary", {}, `Also in your letters (${rest.length})`), rest.map(m => letter(m))) : null);
    const right = h("div", {}, h("h2", { style: { "margin-top": "6px" } }, "What you can do"),
      Object.entries(by).map(([p, ss]) => h("div", { class: "item" }, h("p", {}, h("button", { class: "link tag", style: { ...paint(c[p]), color: "var(--ink)", "text-decoration": "none" }, onclick: () => openProject(p) }, net.projects[p].title)),
        h("div", { class: "pills" }, ss.filter(s => s.kind === "screen.button").map(s => h("button", { class: "pill", style: paint(c[p]), onclick: () => report(p, s.args[1], s.args[0]) }, s.args[0]))),
        ss.filter(s => s.kind === "screen.say").map(s => h("p", { class: "soft", style: { margin: "8px 0 0" } }, s.args.join(" "))))),
      Object.keys(by).length ? h("p", { class: "small soft" }, "These come from the rules of the projects you are in. Change the rule and everyone’s page changes.") : h("p", {}, "Join a project and its rules will put things here. ", h("a", { href: "#network" }, "See the network"), "."));
    page.append(h("div", { class: "cols" }, left, right));
  }

  // One question at a time, whatever it is about. Skipping is always there.
  let more = false;
  function asking() {
    const a = state.ask, m = state.manners, c = colours(state.network);
    if (!a || (m.hushed && !more)) return h("div", { class: "ask rest" }, h("p", {}, m.hushed || "Nobody is asking you anything."), a ? h("button", { class: "link", onclick: () => { more = true; render(); } }, "Ask me something anyway") : null);
    const words = h(a.words === "must" ? "textarea" : "input", { id: "askwords", placeholder: a.words === "must" ? "" : "In your own words, if you like", "aria-label": "In your own words" });
    const reply = choice => async () => { more = false; act({ do: "reply", id: a.id, choice, says: words.value }, choice === "skip" ? "Skipped." : a.private ? "Kept, on this machine only." : "Answered."); };
    return h("div", { class: "ask", id: "ask", style: a.project ? paint(c[a.project]) : {} }, h("h2", {}, a.title), h("p", {}, a.says), a.more ? h("p", { class: "more" }, a.more) : null,
      a.try ? h("div", { class: "pills" }, a.try.map(t => h("button", { class: "plain", onclick: () => { words.value = t + " "; words.focus(); } }, t))) : null,
      a.words ? words : null,
      h("div", { class: "row" }, a.choices.map(x => h("button", { onclick: reply(x.key) }, x.says)), a.words === "must" ? h("button", { onclick: reply("") }, "Keep it") : null, h("button", { class: "link", id: "skip", onclick: reply("skip") }, "Skip")),
      h("details", {}, h("summary", {}, "Why am I being asked?"), h("p", { class: "small" }, a.why), a.by ? h("button", { class: "link", onclick: () => openProject(a.by.project, a.by.rule) }, `See the rule in ${state.network.projects[a.by.project].title}`) : null,
        h("p", { class: "small" }, `At most ${m.most} questions a day, never between ${m.quiet[0]} and ${m.quiet[1]} o’clock. A skipped one comes back after ${m.again} days and stops after ${m.skips} skips. `, m.by ? `Settled by ${m.by}.` : "None of your projects has settled this, so these are the app’s own numbers."),
        "speechSynthesis" in window ? h("button", { class: "link", onclick: () => speechSynthesis.speak(new SpeechSynthesisUtterance(a.says)) }, "Read it out") : null));
  }

  function letter(m, mineToAnswer) {
    const c = colours(state.network), p = state.network.projects[m.report.project], r = m.report;
    const box = h("div"), did = m.for_me.map(i => m.steps[i]);
    const facts = Object.entries(r.facts || {});
    return h("div", { class: "item" }, h("p", {}, h("span", { class: "tag", style: paint(c[p.name]) }, p.title)),
      h("h3", {}, `${name(m.from)}: ${spaced(r.event[0])}${r.event.length > 1 ? ", " + r.event.slice(1).join(", ") : ""}`),
      r.says && h("p", {}, r.says),
      did.length ? did.map(s => h("p", {}, h("b", {}, "For you: "), spaced(s.action), s.args.filter(a => !Array.isArray(a)).length ? ", " + s.args.filter(a => !Array.isArray(a)).join(", ") : "")) : null,
      m.answers.map(a => h("p", {}, h("b", {}, name(a.from), ": "), [a.choice !== "seen" && a.choice, a.says].filter(Boolean).join(". "))),
      h("details", {}, h("summary", {}, "What the agents did, and why"), m.steps.map(s => h("p", { class: "small" }, `${spaced(s.action)}: ${s.args.map(a => Array.isArray(a) ? a.map(name).join(" and ") : a).join(", ")}. `, s.state !== "done" ? s.state + ". " : "", h("button", { class: "link", onclick: () => openProject(s.because.project, s.because.rule) }, `Because of ${spaced(s.because.rule)}, ${s.because.project} r${s.because.revision}`))),
        facts.length ? h("p", { class: "small soft" }, "Reported: ", facts.map(([k, v]) => `${spaced(k)}: ${v === true ? "yes" : v === false ? "no" : v}`).join(", ")) : null,
        h("p", { class: "small soft" }, `Sealed to ${m.readers} ${m.readers === 1 ? "reader" : "readers"}. Thrown away on ${shortDate(m.expires)}.`)),
      mineToAnswer && h("div", { class: "row" }, h("button", { onclick: e => { e.target.hidden = true; box.append(machine(m)); } }, "Build an answer"), h("button", { class: "plain", onclick: () => act({ do: "answer", proposal: m.id, choice: "yes" }, "Said yes.") }, "Yes"), h("button", { class: "plain", onclick: () => act({ do: "answer", proposal: m.id, choice: "not this time" }, "Said not this time. Nobody is told why.") }, "Not this time")), box);
  }

  // The answering machine. You do not type into an empty box: you set how hard
  // this landed, how long it lingers and how much is enough, and watch the signal.
  function machine(m) {
    const kind = m.report.project + " " + m.report.event[0], kept = state.ledger.filter(e => e.kind === "machine");
    const same = kept.find(e => e.tag === kind), v = { hit: .8, gain: .9, fade: 60, gate: .4, ...(same?.dials || {}) }, mins = Math.max(0, (state.network.now - m.at) / 6e4);
    const words = h("textarea", { id: "words", value: same?.text || "" }), svg = h("svg", { viewBox: "0 0 600 150", preserveAspectRatio: "none", role: "img", "aria-label": "How strong the signal still is" }), verdict = h("p"), keep = h("input", { type: "checkbox", id: "keepm", checked: !same });
    const send = h("button", { id: "sendm", onclick: async () => {
      if (keep.checked && words.value.trim()) await post({ do: "keep", kind: "machine", tag: kind, text: words.value, ask: `${spaced(m.report.event[0])} in ${m.report.project}`, dials: { gain: v.gain, fade: v.fade, gate: v.gate } });
      act({ do: "answer", proposal: m.id, choice: "seen", says: words.value }, "Sent, to the people in this only.");
    } }, "Send it");
    const fmt = { hit: x => Math.round(x * 100) + "%", gain: x => "×" + x.toFixed(2), fade: x => x < 90 ? Math.round(x) + " min" : x < 2880 ? Math.round(x / 60) + " hours" : Math.round(x / 1440) + " days", gate: x => Math.round(x * 100) + "%" };
    const level = t => Math.min(1.5, v.hit * v.gain * 2 ** (-t / v.fade));
    const update = () => {
      const span = Math.max(mins * 1.6, v.fade * 3), y = l => 142 - Math.min(1.15, l) * 118, pts = Array.from({ length: 61 }, (_, i) => `${i * 10},${y(level(span * i / 60))}`), now = level(mins), pass = now >= v.gate;
      svg.replaceChildren(h("path", { d: `M0,142L${pts.join("L")}L600,142Z`, fill: pass ? "#55C43A" : "#D6DAEC" }), h("path", { d: `M0 ${y(v.gate)}H600`, stroke: "#10163A", "stroke-width": 3, "stroke-dasharray": "8 7" }), h("circle", { cx: mins / span * 600, cy: y(now), r: 8, fill: "#FF5C9A", stroke: "#fff", "stroke-width": 3 }));
      verdict.textContent = pass ? `Right now it stands at ${Math.round(now * 100)}%, over your gate. It answers.` : `Right now it stands at ${Math.round(now * 100)}%, under your gate. It stays quiet. Turn something up if that feels wrong.`;
      send.disabled = !pass || !words.value.trim();
    };
    const dial = (k, label, min, max, log) => { const out = h("output", {}, fmt[k](v[k])); return h("div", {}, h("label", { for: "d-" + k }, label, " ", out), h("input", { type: "range", id: "d-" + k, min: 0, max: 100, value: log ? 100 * Math.log(v[k] / min) / Math.log(max / min) : 100 * (v[k] - min) / (max - min), oninput: e => { const f = e.target.value / 100; v[k] = log ? min * (max / min) ** f : min + (max - min) * f; out.textContent = fmt[k](v[k]); update(); } })); };
    words.addEventListener("input", update);
    const box = h("div", { class: "machine" }, svg, verdict, h("div", { class: "dials" }, dial("hit", "How it landed", 0, 1), dial("gain", "How much it matters", 0, 1.5), dial("fade", "How long it lingers", 5, 20160, true), dial("gate", "Enough to answer", .05, 1)),
      h("label", { for: "words" }, "What you want to come of it"), words,
      kept.length ? h("div", { class: "row small" }, "Use one you built: ", kept.map(e => h("button", { class: "link", onclick: () => { words.value = e.text; Object.assign(v, e.dials); box.replaceWith(machineWith(m, e)); } }, e.ask))) : null,
      h("label", { class: "row" }, keep, "Keep this machine for next time"), h("div", { class: "row" }, send));
    update();
    return box;
  }
  function machineWith(m, e) { const i = state.ledger.findIndex(x => x === e); const copy = { ...e, tag: m.report.project + " " + m.report.event[0] }; state.ledger.unshift(copy); const el = machine(m); state.ledger.shift(); return el; }

  function proposal(p) {
    const net = state.network, proj = net.projects[p.project], c = colours(net), t = state.tallies[p.id], mine = p.ballots[state.me.id], reason = h("input", { id: "why-" + p.id.slice(0, 8), placeholder: "Why, if you want to say" });
    const old = proj.revisions.at(-1).text.trim().split("\n"), now = p.text.trim().split("\n"), can = state.voters[p.project].includes(state.me.id);
    const words = h("input", { id: "obj-" + p.id.slice(0, 8), placeholder: "What does that mean?" });
    const vote = choice => () => act({ do: "ballot", project: p.project, proposal: p.id, choice, reason: reason.value }, "Answered: " + choice + ".");
    return h("div", { class: "item" }, h("p", {}, h("span", { class: "tag", style: paint(c[p.project]) }, `${proj.title}, revision ${p.revision}`)), h("h3", {}, p.why || "No reason given"), h("p", { class: "small soft" }, `Proposed by ${name(p.by)} on ${shortDate(p.at)}. ${t.yeses} yes so far, and it needs ${t.needs}.`),
      h("pre", {}, old.filter(l => !now.includes(l)).map(l => h("div", { class: "out" }, "– " + l)), now.filter(l => !old.includes(l)).map(l => h("div", { class: "in" }, "+ " + l))),
      proj.objections.filter(o => o.proposal === p.id).map(o => hearing(o)),
      can ? [mine ? h("p", {}, `You said ${mine.choice}. You can change it until this closes.`) : null, reason, h("div", { class: "row", style: { "margin-top": "10px" } }, h("button", { onclick: vote("yes") }, "Yes"), h("button", { class: "plain", onclick: vote("no") }, "No"), h("button", { class: "plain", onclick: vote("not bothered") }, "Not bothered"))] : h("p", { class: "small" }, "You can object. You get a vote once enough members have vouched for you."),
      h("details", {}, h("summary", {}, "Object, or ask what something means"), words, h("p", { style: { "margin-top": "8px" } }, h("button", { onclick: () => act({ do: "object", project: p.project, proposal: p.id, says: words.value }, "Raised. Counting waits until you have been heard.") }, "Raise it"))));
  }
  function hearing(o) {
    const text = h("input", { id: "sb-" + o.id.slice(0, 8), placeholder: "Say their side, in your words" }), p = state.network.projects[o.project];
    const waiting = o.state === "open" && o.tries.find(t => !t.heard && t.by !== state.me.id && (t.by === o.by ? inside(p) : o.by === state.me.id));
    return h("div", {}, objectionView(state, o), waiting ? h("div", { class: "row" }, h("b", {}, "Is that what was meant?"), h("button", { onclick: () => act({ do: "heard", project: o.project, try: waiting.id, heard: "yes" }, "Yes, that’s it.") }, "Yes, that’s it"), h("button", { class: "plain", onclick: () => act({ do: "heard", project: o.project, try: waiting.id, heard: "no" }, "No, that’s not it.") }, "No, that’s not it")) : null,
      o.state === "open" && inside(p) ? h("div", { class: "row" }, text, h("button", { class: "plain", onclick: () => act({ do: "sayback", project: o.project, objection: o.id, text: text.value }, "Said back.") }, "Say it back")) : null);
  }

  // Reporting that something happened. It goes to the people it concerns, sealed.
  function report(project, event, title) {
    const net = state.network, p = net.projects[project], ran = p.ran.at(-1)?.revision;
    const rules = (state.aloud[`${project} ${ran}`] || []), hit = [], todo = [event];
    while (todo.length) { const e = todo.shift(); for (const r of rules) if (!hit.includes(r) && r.whens.some(w => w.target === e)) { hit.push(r); todo.push(...r.thens.map(t => t.target)); } }
    const args = rules.flatMap(r => r.whens).find(w => w.target === event)?.args.filter(a => a.kind === "word") || [], groups = [...new Set(hit.flatMap(r => r.groups))], needs = [...new Set(hit.flatMap(r => r.needs))], facts = Object.fromEntries((state.facts[project] || []).map(f => [f.name, f.says]));
    const people = p.members.map(m => m.id), wordEls = args.map(a => h("input", { id: "w-" + a.word })), note = h("input", { id: "note" }), days = h("select", { id: "days" }, [[1, "tomorrow"], [3, "in three days"], [7, "in a week"], [30, "in a month"]].map(([v, t]) => h("option", { value: v, selected: v === 3 }, t)));
    const groupEls = Object.fromEntries(groups.map(g => [g, h("div", { class: "pills" }, people.map(id => h("label", { class: "row", style: { margin: 0, "font-weight": 400 } }, h("input", { type: "checkbox", value: id }), name(id))))]));
    const needEls = Object.fromEntries(needs.map((n, i) => [n, h("input", { id: "f-" + i, placeholder: "yes, no or a number" })]));
    const read = v => { v = v.trim().toLowerCase(); return v === "" ? null : ["yes", "y", "true"].includes(v) ? true : ["no", "n", "false"].includes(v) ? false : isNaN(+v) ? v : +v; };
    openDrawer(h("h1", {}, title || spaced(event)), h("p", { class: "soft" }, `In ${p.title}. This goes only to the people it concerns.`),
      args.map((a, i) => [h("label", { for: wordEls[i].id }, spaced(a.word).replace(/^./, x => x.toUpperCase())), wordEls[i]]),
      groups.map(g => [h("label", {}, `Who is ${spaced(g)}?`), groupEls[g]]),
      needs.length ? h("h3", { style: { "margin-top": "22px" } }, "What the agents need to know") : null, needs.map(n => [h("label", { for: needEls[n].id }, facts[n] ? facts[n].replace(/^./, x => x.toUpperCase()) : n), needEls[n]]),
      h("label", { for: "note" }, "A note, if you like"), note, h("label", { for: "days" }, "Throw this away"), days,
      h("p", { style: { "margin-top": "20px" } }, h("button", { id: "send", onclick: async () => {
        const circles = Object.fromEntries(Object.entries(groupEls).map(([g, el]) => [g, [...el.querySelectorAll(":checked")].map(x => x.value)]).filter(([, v]) => v.length));
        const f = Object.fromEntries(Object.entries(needEls).map(([n, el]) => [n, read(el.value)]).filter(([, v]) => v != null));
        try { const out = await post({ do: "report", project, event: [event, ...wordEls.map(e => e.value)], facts: f, circles, says: note.value, days: +days.value }); shut(); await load(); render(); say("The agents did this: " + (out.steps.map(names).join("; ") || "nothing")); } catch (e) { say(e.message, true); }
      } }, "Tell the agents")));
  }

  function openDrawer(...kids) { drawer.replaceChildren(h("button", { class: "shut plain", onclick: shut }, "Close"), ...kids.flat(9).filter(Boolean)); drawer.hidden = false; drawer.scrollTop = 0; }
  function shut() { drawer.hidden = true; }
  function openProject(n, rule) {
    const p = state.network.projects[n], me = p.members.find(m => m.id === state.me?.id), says = h("input", { id: "objsay", placeholder: "What happened, and what should have" }), on = h("select", { id: "objrule" }, h("option", { value: "" }, "The whole project"), (state.aloud[`${n} ${p.revisions.length}`] || []).filter(r => r.project === n).map(r => h("option", { value: r.name, selected: r.name === rule }, spaced(r.name))));
    openDrawer(projectView(state, n, state.me && h("div", {}, h("div", { class: "row", style: { margin: "14px 0" } },
      me ? h("button", { class: "plain", onclick: () => act({ do: "leave", project: n }, "You’re out. Nobody is asked why.").then(ok => ok && shut()) }, "Leave") : h("button", { onclick: () => act({ do: "join", project: n }, "You’re in.").then(ok => ok && openProject(n)) }, "Join"),
      h("button", { class: "plain", onclick: () => { const r = p.revisions.at(-1).reading; openDraft(draftFrom(r, me ? r.revision + 1 : r.revision)); if (!me) { shop.d.from = { project: n, revision: r.revision }; shop.d.project = "my-" + n; shop.d.revision = 1; shop.text = toText(shop.d); } shut(); location.hash = "#workshop"; render(); } }, me ? "Change it in the workshop" : "Take a copy to the workshop")),
      me ? null : (state.arriving[n] || []).length ? state.arriving[n].map(w => h("p", { class: "item" }, w.args[0], h("span", { class: "small soft" }, ` Said here because of “${spaced(w.rule.rule)}”, settled in ${state.network.projects[w.rule.project].title} r${w.rule.revision}.`))) : h("p", { class: "small soft" }, "Before you join: what you sign here is copied to other people’s machines, and those copies do not come back if you leave."),
      h("p", { class: "small" }, "In it: ", p.members.map((m, i) => [i ? ", " : "", name(m.id), !state.voters[n].includes(m.id) ? [" (no vote yet", me && m.id !== state.me.id && state.voters[n].includes(state.me.id) && !m.vouched.includes(state.me.id) ? [", ", h("button", { class: "link", onclick: () => act({ do: "vouch", project: n, who: m.id }, "Vouched.").then(() => openProject(n)) }, "vouch for them")] : "", ")"] : ""])),
      h("details", { open: !!rule }, h("summary", {}, "Object to a rule"), on, h("div", { style: { height: "8px" } }), says, h("p", { style: { "margin-top": "8px" } }, h("button", { onclick: () => act({ do: "object", project: n, rule: on.value, says: says.value }, "Raised.").then(ok => ok && openProject(n)) }, "Raise it"))),
      p.objections.filter(o => o.state === "open" && !o.proposal).length ? h("details", {}, h("summary", {}, "Say someone’s side back"), p.objections.filter(o => o.state === "open" && !o.proposal).map(hearing)) : null)));
  }

  // Yourself: questions that draw your values out, and what you have kept.
  function yourself() {
    const q = state.question, text = h("textarea", { id: "answer" }), hold = h("input", { id: "hold", placeholder: "In one sentence, the way you’d say it" });
    const list = (kind) => state.ledger.map((e, i) => ({ ...e, i })).filter(e => e.kind === kind);
    const forget = e => h("button", { class: "link small", onclick: () => act({ do: "forget", index: e.i }, "Forgotten.") }, "Forget this");
    const server = h("input", { id: "server", value: state.machine.server, placeholder: "http://…" }), m = state.machine;
    page.append(h("div", { class: "cols" }, h("div", {}, h("p", { class: "soft" }, "Only on this machine"), h("h1", {}, q.ask),
      q.try ? h("div", { class: "pills", style: { margin: "14px 0" } }, q.try.map(t => h("button", { class: "plain", onclick: () => { text.value = t + " "; text.focus(); } }, t))) : null,
      h("label", { for: "answer" }, "What you’d do"), text, h("label", { for: "hold" }, "So what do you hold to be true?"), hold,
      h("div", { class: "row", style: { "margin-top": "14px" } }, h("button", { id: "keepv", onclick: () => act({ do: "keep", kind: "value", ask: q.ask, tag: q.tag, text: text.value, hold: hold.value }, "Kept in your private ledger.") }, "Keep it"), h("button", { class: "plain", onclick: () => act({ do: "keep", kind: "value", ask: q.ask, tag: q.tag, text: "Skipped." }, "Skipped.") }, "Ask me something else")),
      h("h2", {}, "What you hold to be true"),
      list("value").filter(e => e.hold).reverse().map(e => h("div", { class: "item" }, h("h3", {}, "“", e.hold, "”"), h("p", { class: "small soft" }, e.text), h("div", { class: "row" }, h("button", { class: "plain", onclick: () => { openDraft(blank(e.hold.replace(/"/g, "’"))); location.hash = "#workshop"; } }, "Build on this in the workshop"), forget(e)))),
      list("value").some(e => e.hold) ? null : h("p", { class: "soft" }, "Nothing yet. A sentence you keep here can become the axiom of a project of your own.")),
      h("div", {}, h("h2", { style: { "margin-top": "6px" } }, "Machines you built"), list("machine").map(e => h("div", { class: "item" }, h("b", {}, e.ask), h("p", {}, e.text), forget(e))), list("machine").length ? null : h("p", { class: "soft" }, "When you build an answer to a letter, you can keep the machine that made it."),
        h("h2", {}, "This machine"), h("p", {}, `It holds ${state.network.count} public statements and ${m.letters} sealed letters. Another machine showing the same mark, `, h("b", {}, state.heads), ", holds exactly the same statements."),
        Object.entries(m.links).map(([a, s]) => h("p", { class: "small" }, `${a}: ${s}`)),
        h("label", { for: "server" }, "Server that helps machines find each other"), server, h("p", { style: { "margin-top": "8px" } }, h("button", { class: "plain", onclick: () => act({ do: "connect", server: server.value }, "Saved.") }, "Save")),
        h("p", { class: "small soft" }, m.model ? "Agents on this machine use Claude Haiku." : "There is no key for Claude on this machine, so projects you found here use the plain stand-in. It cannot interpret, and asks you to judge each condition."), h("p", { class: "small soft" }, "Your things are in " + m.home),
        h("h2", {}, "Leave for good"), h("p", {}, "This leaves every project and clears this character from the machine. You keep a readable copy of your private ledger."), h("details", {}, h("summary", {}, "I want to go"), h("button", { onclick: async () => { try { const r = await post({ do: "farewell" }); as = ""; await load(); render(); say("Gone. Your ledger is in " + r.taken); } catch (e) { say(e.message, true); } } }, "Leave now")))));
  }

  who.addEventListener("change", async () => {
    if (who.value) { as = who.value; shut(); await load(); render(); return; }
    const n = h("input", { id: "newname", maxlength: 40 });
    openDrawer(h("h1", {}, "Another character"), h("p", {}, "It has its own key, its own ledger and its own standing. Nothing public says it is you. Writing the same way, or at the same moment, still can."), h("label", { for: "newname" }, "Name"), n, h("p", { style: { "margin-top": "14px" } }, h("button", { onclick: async () => { const v = n.value.trim(); if (await act({ do: "character", name: v }, "Hello, " + v + ".")) { as = v; shut(); await load(); render(); } } }, "Make it")));
    who.value = as;
  });
  addEventListener("hashchange", () => { shut(); if (state) render(); });
  addEventListener("keydown", e => { if (e.key === "Escape") shut(); });
  setInterval(async () => {
    const busy = document.activeElement && /INPUT|TEXTAREA|SELECT/.test(document.activeElement.tagName) || !drawer.hidden || document.querySelector(".machine") || location.hash === "#workshop" || document.hidden || page.querySelector("details[open]") || document.getElementById("play")?.textContent === "Pause";
    if (busy) return;
    try { await load(); if (stamp() !== shown) render(); } catch { /* the app was closed */ }
  }, 5000);
  load().then(render);
}
