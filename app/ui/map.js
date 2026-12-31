// The network, seen from above. Projects stand on the ones below them. The same
// file draws the app's Network page and the overview published on the web.
"use strict";
const COLOURS = ["#2747E8", "#FF5C9A", "#55C43A", "#FFCB2E", "#FF7F2A", "#17B5C9", "#9B5DE5", "#E0353B", "#8A6A4F", "#7C86B8"];
const DARK = new Set(["#2747E8", "#9B5DE5", "#E0353B", "#8A6A4F"]);

function h(tag, attrs, ...kids) {
  const svg = ["svg", "g", "path", "circle", "text", "line", "rect", "animateMotion", "tspan", "title"].includes(tag) && (tag !== "title");
  const el = svg ? document.createElementNS("http://www.w3.org/2000/svg", tag) : document.createElement(tag);
  for (const [k, v] of Object.entries(attrs || {})) {
    if (v == null || v === false) continue;
    if (k.startsWith("on")) el.addEventListener(k.slice(2), v);
    else if (k === "style" && typeof v === "object") for (const [a, b] of Object.entries(v)) el.style.setProperty(a, b);
    else if (k === "value" && !svg) el.value = v;
    else if (["checked", "disabled", "hidden", "selected", "open"].includes(k)) el[k] = v;
    else el.setAttribute(k, v);
  }
  for (const kid of kids.flat(9)) if (kid != null && kid !== false) el.append(kid.nodeType ? kid : String(kid));
  return el;
}

const spaced = s => String(s).replace(/[._]/g, " ");
const day = 864e5;
const shortDate = t => new Date(t).toLocaleDateString("en-GB", { day: "numeric", month: "short", timeZone: "UTC" });

function colours(net) {
  const c = {};
  net.order.forEach((n, i) => { c[n] = COLOURS[i % COLOURS.length]; });
  return c;
}
const on = c => DARK.has(c) ? "#FFFFFF" : "#10163A";
const paint = c => ({ "--c": c, "--on": on(c) });

// Everything the picture needs, as it was at one moment.
function asOf(pub, t) {
  const net = pub.network, out = [];
  for (const name of net.order) {
    const p = net.projects[name];
    if (p.at > t) continue;
    const revs = p.revisions.filter(r => r.at <= t), cur = revs[revs.length - 1];
    let ran = 0;
    for (const r of p.ran) if (r.from <= t) ran = r.revision;
    const log = net.log.filter(l => l.project === name && l.at <= t);
    const joins = log.filter(l => l.kind === "join" || l.kind === "found").length, left = log.filter(l => l.kind === "leave").length;
    const argued = p.objections.filter(o => o.at <= t && !(o.closed_at && o.closed_at <= t));
    const stuck = cur.n !== ran;
    out.push({
      name, p, cur, ran, joins: joins - left, left, argued, stuck,
      lit: log.some(l => l.at > t - 7 * day),
      open: p.proposals.filter(x => x.at <= t && !(x.decided_at && x.decided_at <= t)),
      links: cur.reading.axioms.filter(a => a.project).map(a => ({ from: a.project, revision: a.revision })),
      fork: p.revisions[0].reading.from,
    });
  }
  return out;
}

function placeAll(items, W, H) {
  const at = {}, depth = {}, by = Object.fromEntries(items.map(i => [i.name, i]));
  const deep = (n, seen = []) => depth[n] ??= seen.includes(n) || !by[n] ? 0 : Math.max(-1, ...by[n].links.map(l => deep(l.from, [...seen, n]))) + 1;
  items.forEach(i => deep(i.name));
  const stood = n => items.filter(i => i.links.some(l => l.from === n)).length;
  const rows = Math.max(1, ...Object.values(depth)), k = Math.min(1, 7.5 / Math.max(6, items.length));
  items.forEach((i, x) => {
    const row = items.filter(j => depth[j.name] === depth[i.name]), spot = row.indexOf(i);
    const r = (78 + 9 * Math.min(6, stood(i.name))) * Math.max(.74, k);
    const lean = depth[i.name] % 2 ? .16 : -.16;
    at[i.name] = { r, x: W * (row.length === 1 ? .5 + lean : .12 + .76 * spot / (row.length - 1)), y: H - 125 - (H - 250) * depth[i.name] / rows };
  });
  const names = items.map(i => i.name), edges = items.flatMap(i => i.links.filter(l => at[l.from]).map(l => [l.from, i.name]));
  for (let step = 0; step < 400; step++) {
    for (const a of names) for (const b of names) {
      if (a >= b) continue;
      const A = at[a], B = at[b], dx = B.x - A.x || .1, dy = B.y - A.y || .1, d = Math.hypot(dx, dy), want = A.r + B.r + 54;
      if (d < want) { const f = (want - d) / d / 2.4; A.x -= dx * f; A.y -= dy * f * .5; B.x += dx * f; B.y += dy * f * .5; }
    }
    for (const [a, b] of edges) for (const c of names) { // no link should run through a project it has nothing to do with
      if (c === a || c === b) continue;
      const A = at[a], B = at[b], C = at[c], vx = B.x - A.x, vy = B.y - A.y;
      const u = Math.max(0, Math.min(1, ((C.x - A.x) * vx + (C.y - A.y) * vy) / (vx * vx + vy * vy || 1)));
      const dx = C.x - A.x - u * vx || .1, dy = C.y - A.y - u * vy, d = Math.hypot(dx, dy) || .1;
      if (d < C.r + 16) { const f = (C.r + 16 - d) / d * .3; C.x += dx * f; C.y += dy * f * .4; }
    }
    for (const n of names) { const N = at[n]; N.x = Math.max(N.r + 8, Math.min(W - N.r - 8, N.x)); N.y = Math.max(N.r + 34, Math.min(H - N.r - 12, N.y)); }
  }
  return at;
}

function robot(x, y, s, c, bg) {
  return h("g", { transform: `translate(${x} ${y}) scale(${s})` },
    h("path", { d: "M50 26V8", stroke: c, "stroke-width": 8, "stroke-linecap": "round" }), h("circle", { cx: 50, cy: 6, r: 8, fill: c }),
    h("rect", { x: 6, y: 24, width: 88, height: 72, rx: 20, fill: c }), h("circle", { cx: 33, cy: 56, r: 10, fill: bg }), h("circle", { cx: 67, cy: 56, r: 10, fill: bg }),
    h("path", { d: "M34 78H66", stroke: bg, "stroke-width": 6, "stroke-linecap": "round" }));
}

function wrap(words, width) {
  const lines = [""];
  for (const w of words.split(" ")) { if ((lines.at(-1) + " " + w).trim().length > width && lines.at(-1)) lines.push(w); else lines[lines.length - 1] = (lines.at(-1) + " " + w).trim(); }
  return lines;
}

function drawMap(pub, t, pick, fixed) {
  const W = 1180, H = 760, items = asOf(pub, t), c = colours(pub.network), at = fixed || placeAll(items, W, H);
  const svg = h("svg", { class: "map", viewBox: `0 0 ${W} ${H}`, role: "group", "aria-label": "Projects and what each one stands on" });
  const under = h("g"), over = h("g"), dots = h("g");
  for (const i of items) {
    const B = at[i.name];
    const incoming = i.links.filter(l => at[l.from]);
    if (i.fork && at[i.fork.project]) {
      const A = at[i.fork.project];
      under.append(h("path", { d: `M${A.x} ${A.y}L${B.x} ${B.y}`, stroke: "#10163A", "stroke-width": 4, "stroke-dasharray": "3 11", "stroke-linecap": "round" }));
    }
    // Its axioms sit round the rim, on the side they come from, never on top of each other.
    const rim = incoming.map(l => ({ l, a: Math.atan2(at[l.from].y - B.y, at[l.from].x - B.x) })).sort((x, y) => x.a - y.a), room = 44 / (B.r + 7);
    for (let k = 0; k < 60; k++) rim.forEach((x, n) => { const y = rim[(n + 1) % rim.length], gap = y.a - x.a + (n === rim.length - 1 ? 2 * Math.PI : 0); if (rim.length > 1 && gap < room) { x.a -= (room - gap) / 2; y.a += (room - gap) / 2; } });
    for (const { l, a } of rim) {
      const ex = B.x + Math.cos(a) * (B.r + 7), ey = B.y + Math.sin(a) * (B.r + 7), A = at[l.from], dx = ex - A.x, dy = ey - A.y, d = Math.hypot(dx, dy), src = items.find(x => x.name === l.from);
      const sx = A.x + dx / d * (A.r - 4), sy = A.y + dy / d * (A.r - 4);
      const old = src && src.cur.n > l.revision, path = `M${sx} ${sy}L${ex} ${ey}`;
      under.append(h("path", { d: path, stroke: c[l.from], "stroke-width": 11, "stroke-linecap": "round", opacity: old ? .45 : 1 }));
      if (src?.lit && !matchMedia("(prefers-reduced-motion:reduce)").matches)
        under.append(h("circle", { r: 5, fill: "#fff" }, h("animateMotion", { path, dur: `${1.6 + d / 300}s`, repeatCount: "indefinite" })));
      dots.append(h("g", {}, h("circle", { cx: ex, cy: ey, r: 19, fill: old ? "#fff" : c[l.from], stroke: old ? c[l.from] : "#fff", "stroke-width": 4 }),
        h("text", { x: ex, y: ey + 5.5, "text-anchor": "middle", "font-size": 15, "font-weight": 700, fill: old ? "#10163A" : on(c[l.from]) }, "r" + l.revision)));
    }
    const col = c[i.name], ink = on(col), big = B.r > 74, title = wrap(i.p.title, B.r / 7), roomy = B.r > 100, all = roomy ? wrap(i.p.about, 21) : [], lines = all.slice(0, 3), top = B.y - (roomy ? B.r * .28 : 6) - (title.length - 1) * 12;
    if (all.length > 3) lines[2] = lines[2].replace(/[ .,;:]*$/, "…");
    const g = h("g", { class: "p", tabindex: 0, role: "button", "aria-label": `${i.p.title}, revision ${i.cur.n}`, onclick: () => pick(i.name), onkeydown: e => (e.key === "Enter" || e.key === " ") && (e.preventDefault(), pick(i.name)) },
      i.lit && h("circle", { cx: B.x, cy: B.y, r: B.r + 9, fill: col, opacity: .22 }),
      h("circle", { cx: B.x, cy: B.y, r: B.r, fill: col }),
      title.map((l, k) => h("text", { x: B.x, y: top + k * 24, "text-anchor": "middle", "font-size": big ? 23 : 18, "font-weight": 700, fill: ink }, l)),
      lines.map((l, k) => h("text", { x: B.x, y: top + (title.length - 1) * 24 + 22 + k * 17, "text-anchor": "middle", "font-size": 14, "font-weight": 500, fill: ink }, l)),
      robot(B.x - 13, B.y + (roomy ? B.r * .5 : 22), .24, ink, col),
      h("text", { x: B.x + 17, y: B.y + (roomy ? B.r * .5 : 22) + 19, "font-size": 15, "font-weight": 600, fill: ink }, "r" + (i.ran || "–")));
    const talk = i.argued.length || i.stuck || i.open.length;
    if (talk) {
      const says = i.argued.length ? "being argued" : i.open.length ? `r${i.open[0].revision} being decided` : i.ran ? `r${i.cur.n} waiting` : "no code yet";
      const w = says.length * 7.6 + 24, x = B.x + B.r * .42, y = B.y - B.r - 14;
      g.append(h("rect", { x: x - 12, y: y - 4, width: w, height: 28, rx: 14, fill: "#10163A" }), h("path", { d: `M${x + 6} ${y + 20}l-7 14 20-13z`, fill: "#10163A" }),
        h("text", { x: x - 12 + w / 2, y: y + 15, "text-anchor": "middle", "font-size": 14.5, "font-weight": 600, fill: "#fff" }, says));
    }
    over.append(g);
  }
  svg.append(under, over, dots);
  return svg;
}

function person(pub, id) { return pub.network.people[id]?.name || "someone"; }
function namedText(pub, s) { return String(s).replace(/\b[0-9a-f]{64}\b/g, x => person(pub, x)); }

function reasonView(pub, r) {
  return h("div", { class: "item" }, h("h3", {}, r.says[0].toUpperCase() + r.says.slice(1)),
    r.trial && r.trial.facts && Object.keys(r.trial.facts).length ? h("p", { class: "small soft" }, "Tried with: ", Object.entries(r.trial.facts).map(([k, v]) => [k, v === true ? "yes" : v === false ? "no" : Array.isArray(v) ? v.join(" and ") : v && typeof v === "object" ? Object.entries(v).map(x => x.join(" ")).join(" and ") : v]).filter(([, v]) => v !== "").map(([k, v]) => `${spaced(k)} ${v}`).join(", ")) : null,
    r.readings && h("div", { class: "two" }, Object.entries(r.readings).map(([who, did]) => h("div", {}, h("b", {}, who), did.map(d => h("div", { class: "small" }, d))))));
}

function objectionView(pub, o) {
  return h("div", { class: "item" }, h("p", {}, h("b", {}, person(pub, o.by), o.rule ? ` on ${spaced(o.rule)}: ` : ": "), o.says),
    o.tries.map(t => h("p", { class: "small", style: { "margin-left": "20px" } }, h("b", {}, person(pub, t.by), " said it back: "), t.text, h("span", { class: "soft" }, t.heard === "yes" ? "  Yes, that’s it." : t.heard === "no" ? "  No, that’s not it." : "  Not answered yet."))),
    o.state !== "open" && h("p", { class: "small soft" }, o.state === "heard" ? "Both agreed they were heard." : "Not agreed they were heard. That stays on the record."));
}

// Everything public about one project.
// People a rule has called to hear a dispute. If you are one and have not
// answered yet, you are not shown what the others said. Nobody is shown who
// passed, though the signed record would tell anyone who went looking.
function hearingView(pub, x) {
  const mine = pub.ask?.id === "witness " + x.id, said = x.seats.filter(s => s.choice && s.choice !== "pass");
  const settled = pub.network.projects[x.by?.project];
  return h("div", { class: "item" }, h("h2", {}, x.state === "heard" ? "What the witnesses said" : "In dispute"), h("p", {}, x.says),
    said.map(s => h("p", {}, h("b", {}, mine ? "A witness has answered." : person(pub, s.who) + ": "), mine ? " You will see it once you have." : `${s.choice}${s.says ? ". " + s.says : ""}`)),
    x.by ? h("p", { class: "small soft" }, x.state === "heard" ? "This settles nothing by itself. Anyone in the project can now propose better words. " : `${said.length} ${said.length === 1 ? "person has" : "people have"} answered so far. `, `Witnesses are called by “${spaced(x.by.rule)}”, settled in ${settled.title} r${x.by.revision}. The agents’ code of ${x.run_by} worked out who.`) : h("p", { class: "small soft" }, "No rule running here says who hears a dispute, so nobody has been called."));
}

function projectView(pub, name, actions) {
  const net = pub.network, p = net.projects[name], cur = p.revisions.at(-1), c = colours(net), ran = p.ran.at(-1)?.revision || 0;
  const above = net.order.filter(n => net.projects[n].revisions.at(-1).reading.axioms.some(a => a.project === name));
  const code = net.projects[name].agents.map(a => [a, cur.works[a]]).filter(x => x[1]);
  const rules = pub.aloud[`${name} ${cur.n}`] || [];
  return [
    h("h1", {}, h("span", { class: "disc", style: { background: c[name], width: "34px", height: "34px", "margin-right": "12px", "vertical-align": "-3px" } }), p.title),
    h("p", {}, p.about), actions || null,
    cur.reading.axioms.filter(a => a.text).map(a => h("p", { style: { "font-size": "22px", "font-weight": 700 } }, "“", a.text, "”")),
    h("p", { class: "soft" }, `Revision ${cur.n}. `, ran === cur.n ? "The agents are running it." : ran ? `The agents are still running revision ${ran}.` : "The agents have nothing running yet.", p.left ? ` ${p.left} ${p.left === 1 ? "person has" : "people have"} left.` : ""),
    h("div", { class: "shelf" }, cur.reading.axioms.filter(a => a.project).map(a => {
      const newer = net.projects[a.project].revisions.length > a.revision;
      return h("span", { class: "ax", style: { ...paint(c[a.project]), "padding-right": "16px" } }, `stands on ${net.projects[a.project].title} r${a.revision}${newer ? `, r${net.projects[a.project].revisions.length} exists` : ""}`);
    }), above.map(a => h("span", { class: "ax", style: { "--c": "#fff", "--on": "#10163A", border: `3px solid ${c[a]}`, "padding-right": "16px" } }, `${net.projects[a].title} stands on this`))),
    cur.reasons.length ? [h("h2", {}, "Waiting for people to settle"), cur.reasons.map(r => reasonView(pub, r))] : null,
    p.objections.some(o => o.state === "open") ? [h("h2", {}, "Being argued"), p.objections.filter(o => o.state === "open").map(o => objectionView(pub, o))] : null,
    (p.hearings || []).filter(x => x.state !== "overtaken").map(x => hearingView(pub, x)),
    h("h2", {}, "The rules, read aloud"),
    rules.map(r => h("div", { class: "item" }, h("h3", {}, h("span", { class: "tag", style: paint(c[r.project]) }, spaced(r.name)), r.project !== name && h("span", { class: "soft small" }, ` from ${net.projects[r.project].title} r${r.revision}`)), h("p", {}, r.says))),
    h("details", {}, h("summary", {}, "The social.code"), h("pre", {}, cur.text)),
    h("details", {}, h("summary", {}, "What the agents may do"), h("p", {}, cur.allow.map(spaced).join(", ") || "Nothing.")),
    code.length ? h("details", {}, h("summary", {}, "The code the agents wrote"), code.map(([a, w], i) => [h("p", {}, h("b", {}, person(pub, a)), ` ${i ? "checked by writing it separately" : "wrote the version that runs"}, using ${w.model}. ${w.note}`), h("pre", {}, w.code)])) : null,
    p.cases.length ? h("details", {}, h("summary", {}, "Cases people wrote"), p.cases.map(x => h("p", {}, `${x.says} `, h("span", { class: "soft" }, person(pub, x.by))))) : null,
    h("details", {}, h("summary", {}, "How it got here"), p.revisions.slice().reverse().map(r => {
      const prop = p.proposals.find(x => x.id === r.proposal);
      return h("div", { class: "item" }, h("h3", {}, `Revision ${r.n}, ${shortDate(r.at)}`), h("p", {}, r.why || "The first one."),
        prop && h("p", { class: "small soft" }, `${prop.tally.yeses} yes out of ${prop.tally.voters}. `, Object.entries(prop.ballots).filter(([, b]) => b.reason).map(([id, b]) => `${person(pub, id)}, ${b.choice}: ${b.reason}`).join("  ")));
    }), p.proposals.filter(x => x.state !== "accepted" && x.state !== "open").map(x => h("p", { class: "soft" }, `${person(pub, x.by)}’s proposal for revision ${x.revision}: ${x.state}. ${x.why}`))),
  ];
}

// The page itself: the street in front, the meter cupboard round the side.
function networkPage(root, pub, openProject) {
  const net = pub.network, from = net.log[0]?.at || net.now, to = Math.max(net.now, from + day), days = Math.max(1, Math.ceil((to - from) / day));
  if (!net.order.length) { root.append(h("h1", {}, "Nothing here yet"), h("p", {}, "The first project founded will show up here.")); return; }
  const fixed = placeAll(asOf(pub, to), 1180, 760), box = h("div"), label = h("b"), figures = h("div", { class: "big" }), cupboard = h("div");
  let timer;
  const kinds = { all: "Everything", rules: "Rules and decisions", agents: "Agents", argue: "Arguments" };
  const belongs = { rules: ["found", "propose", "accepted", "turned-down", "overtaken", "ballot"], agents: ["work", "release", "waiting"], argue: ["object", "sayback", "answer", "heard", "case"] };
  let kind = "all", t = to;
  const draw = () => {
    const items = asOf(pub, t);
    box.replaceChildren(drawMap(pub, t, openProject, fixed));
    label.textContent = shortDate(t);
    const n = (k) => net.log.filter(l => l.at <= t && k.includes(l.kind)).length;
    figures.replaceChildren(...[[items.length, "projects"], [items.reduce((s, i) => s + i.links.length, 0), "links between them"], [items.reduce((s, i) => s + i.cur.n, 0), "revisions agreed"], [n(["release"]), "releases by agents"], [n(["object"]), "objections"], [items.reduce((s, i) => s + i.left, 0), "times someone left"]]
      .map(([b, s]) => h("div", {}, h("b", {}, b), s)));
    const c = colours(net), lines = net.log.filter(l => l.at <= t && l.project && (kind === "all" || belongs[kind].includes(l.kind))).reverse();
    const behind = items.flatMap(i => i.links.filter(l => items.find(x => x.name === l.from)?.cur.n > l.revision).map(l => `${i.p.title} stands on revision ${l.revision} of ${net.projects[l.from].title}, which is now at ${items.find(x => x.name === l.from).cur.n}.`));
    cupboard.replaceChildren(
      behind.length ? h("details", {}, h("summary", {}, `${behind.length} links still point at an older revision`), h("p", { class: "soft" }, "Nobody is moved along without deciding to. Each project stays on the revision it chose until its people vote for a newer one."), behind.map(b => h("p", {}, b))) : "",
      h("h2", {}, "What changed, and why"),
      h("div", { class: "row" }, Object.entries(kinds).map(([k, v]) => h("button", { class: k === kind ? "" : "plain", onclick: () => { kind = k; draw(); } }, v))),
      h("ul", { class: "log" }, lines.slice(0, 60).map(l => h("li", {}, h("span", { class: "soft" }, shortDate(l.at)), h("span", { class: "tag", style: paint(c[l.project]) }, net.projects[l.project].title), h("span", {}, namedText(pub, l.says))))),
      lines.length > 60 ? h("p", { class: "soft" }, `${lines.length - 60} earlier lines. Move the date back to see them.`) : "");
  };
  const slide = h("input", { type: "range", id: "date", min: 0, max: days, value: days, "aria-label": "Date", oninput: e => { t = Math.min(to, from + (+e.target.value) * day + 36e5); draw(); } });
  const play = h("button", { id: "play", onclick: () => {
    if (timer) { clearInterval(timer); timer = 0; play.textContent = "Play from the start"; return; }
    if (+slide.value >= days) slide.value = 0;
    play.textContent = "Pause";
    timer = setInterval(() => { slide.value = +slide.value + 1; t = Math.min(to, from + (+slide.value) * day + 36e5); draw(); if (+slide.value >= days) { clearInterval(timer); timer = 0; play.textContent = "Play from the start"; } }, 650);
    t = Math.min(to, from + (+slide.value) * day + 36e5); draw();
  } }, "Play from the start");
  root.append(box, h("div", { class: "time" }, play, slide, label), figures, cupboard);
  draw();
}
