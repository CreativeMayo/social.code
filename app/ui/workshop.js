// The workshop. You build social.code by putting parts on a floor and joining
// them with belts. The floor and the text are the same thing seen two ways:
// change either and the other follows. Nothing here leaves this machine until
// you publish it.
"use strict";

const PART = {
  source: ["Something happens", "Where a line starts"],
  gate: ["Gate", "Only let it through if…"],
  offer: ["Ask people", "Offer, invite, ask"],
  remind: ["Remind", "Send one nudge"],
  wait: ["Wait", "Give it some hours"],
  note: ["Keep a note", "For the people it concerns"],
  screen: ["Button in the app", "On everyone’s front page"],
  signal: ["Signal", "How strong, how long, how much is enough"],
};
const NEW_THEN = {
  offer: () => ({ target: "turn.offer", args: [W("members")] }),
  remind: () => ({ target: "reminder.send", args: [W("members")] }),
  wait: () => ({ target: "turn.wait", args: [N(24)] }),
  note: () => ({ target: "note.keep", args: [W("members")] }),
  screen: () => ({ target: "screen.button", args: [T("Press me"), T("something.happened")] }),
  signal: () => ({ target: "signal.gain", args: [N(0.75)] }),
};
const W = w => ({ kind: "word", word: w }), T = t => ({ kind: "text", text: t }), N = n => ({ kind: "number", num: n });
const slug = s => s.toLowerCase().trim().replace(/[^a-z0-9]+/g, "_").replace(/^[^a-z]+|_+$/g, "");

function icon(kind) {
  const p = { source: "M50 6 20 56h22l-8 38 40-54H50z", gate: "M12 10v80M88 10v80M12 30 88 54M12 54l76 24", offer: "M50 8a18 18 0 1 0 .1 0M14 92c0-30 18-42 36-42s36 12 36 42z", remind: "M50 10c-22 0-26 18-26 34 0 18-10 22-10 30h72c0-8-10-12-10-30 0-16-4-34-26-34zM40 84a10 10 0 0 0 20 0", wait: "M50 8a42 42 0 1 0 .1 0M50 24v28l20 12", note: "M20 8h44l18 18v66H20zM34 44h34M34 62h34", screen: "M10 16h80v54H10zM34 90h32M50 70v20", signal: "M6 50c10-46 20-46 30 0s20 46 30 0 18-40 28 0" }[kind];
  return h("svg", { viewBox: "0 0 100 100", width: 30, height: 30, "aria-hidden": "true", style: { position: "static" } }, h("path", { d: p, fill: ["source", "offer", "remind"].includes(kind) ? "#10163A" : "none", stroke: "#10163A", "stroke-width": 9, "stroke-linejoin": "round", "stroke-linecap": "round" }));
}
const kindOf = t => t.startsWith("signal.") ? "signal" : t.startsWith("screen.") ? "screen" : /wait/.test(t) ? "wait" : /note|keep|record/.test(t) ? "note" : /remind|nudge|shove/.test(t) ? "remind" : "offer";

const argText = a => a.kind === "word" ? a.word : a.kind === "number" ? String(a.num ?? 0) : /^[a-z_]\w*(\.\w+)+$/i.test(a.text || "") ? a.text : `"${a.text || ""}"`;
const callText = c => [c.target, ...c.args.map(argText)].join(" ");

function toText(d) {
  const out = [`project ${d.project} revision ${d.revision}${d.from ? ` from ${d.from.project} revision ${d.from.revision}` : ""}`, ""];
  for (const a of d.axioms) out.push(a.project ? `axiom ${a.name} from ${a.project} revision ${a.revision}` : `axiom ${a.name} "${a.text}"`);
  if (d.facts.length) out.push("", ...d.facts.map(f => `fact ${f.name} "${f.says}"`));
  const means = [...Object.entries(d.means).map(([w, g]) => `means ${w} ${g.join(" ")}`), ...Object.entries(d.borrowed || {}).map(([w, a]) => `means ${w} from ${a}`)];
  if (means.length) out.push("", ...means);
  for (const r of d.rules) {
    out.push("", `rule ${r.name}:`);
    if (r.layer === "public") out.push("  @layer public");
    if (r.because) out.push(`  because "${r.because}"`);
    for (const g of r.given || []) out.push(`  given "${g}"`);
    for (const w of r.whens) out.push("  when " + callText(w));
    for (const t of r.thens) out.push("  then " + callText(t));
  }
  return out.join("\n") + "\n";
}

const blank = (axiom) => ({
  project: "my-first-project", revision: 1, axioms: axiom ? [{ name: "mine", text: axiom }] : [], facts: [], means: {}, borrowed: {},
  rules: [{ name: "line_1", layer: "public", because: "", given: [], whens: [{ target: "meal.planned", args: [W("meal")] }], thens: [{ target: "turn.offer", args: [W("members"), W("meal")] }] }],
});

const shop = { d: null, text: "", tried: null, error: "", sel: null, open: {}, undo: [], event: "", words: {}, busy: 0 };

function openDraft(d) { shop.d = d; shop.sel = null; shop.open = {}; shop.undo = []; shop.tried = null; shop.text = toText(d); }
function draftFrom(reading, revision) {
  const r = structuredClone(reading);
  return { project: r.project, revision: revision || r.revision, from: r.from && { project: r.from.project, revision: r.from.revision }, axioms: r.axioms, facts: r.facts, means: r.means, borrowed: r.borrowed || {}, rules: r.rules.map(x => ({ ...x, given: x.given || [] })) };
}

function workshopPage(root, app) {
  if (!shop.d) openDraft(blank());
  const { state } = app, net = state.network, c = colours(net);
  const floor = h("div", { class: "floor", id: "floor" }), side = h("div", { class: "side" }), shelf = h("div", { class: "shelf" }), result = h("div", { class: "result" });
  const code = h("textarea", { class: "code", id: "code", spellcheck: "false", "aria-label": "The social.code" });
  const wrong = h("p", { class: "bad" }), inspect = h("div"), runner = h("div");
  let typing;

  const change = (fn) => { shop.undo.push(JSON.stringify(shop.d)); shop.undo.splice(0, shop.undo.length - 60); fn(shop.d); shop.text = toText(shop.d); refresh(); };
  const undo = () => { const last = shop.undo.pop(); if (last) { shop.d = JSON.parse(last); shop.sel = null; shop.text = toText(shop.d); refresh(); } };

  async function refresh(fromText) {
    const turn = ++shop.busy;
    if (!fromText) { code.value = shop.text; draw(); }
    try {
      const got = await app.post({ do: "try", text: shop.text });
      if (turn !== shop.busy) return;
      shop.tried = got; shop.error = "";
      if (fromText) { shop.undo.push(JSON.stringify(shop.d)); shop.d = draftFrom(got.reading); shop.sel = null; }
    } catch (e) { if (turn !== shop.busy) return; shop.error = e.message; }
    wrong.textContent = shop.error;
    draw();
  }
  code.addEventListener("input", () => { shop.text = code.value; clearTimeout(typing); typing = setTimeout(() => refresh(true), 350); });

  // Lines on the floor: your own, then the ones that came with your axioms.
  function lines() {
    const own = shop.d.rules.map((r, i) => ({ r, i, own: true }));
    const came = (shop.tried?.aloud || []).filter(a => a.project !== shop.d.project && !a.counting && !shop.d.rules.some(r => r.name === a.name))
      .map(a => ({ r: { name: a.name, whens: a.whens, thens: a.thens, given: a.given || [] }, own: false, project: a.project, revision: a.revision }));
    return [...own, ...came];
  }
  const PW = 150, PH = 82, GAP = 36, LX = 30, LY = 46, LH = 148;

  function draw() {
    floor.replaceChildren();
    const svg = h("svg"), all = lines(), spots = [];
    let wide = 700;
    all.forEach((l, n) => {
      const y = LY + n * LH, parts = [...l.r.whens.map((w, k) => ["source", w, k]), ...l.r.given.map((g, k) => ["gate", g, k]), ...l.r.thens.map((t, k) => ["then", t, k])];
      l.y = y; l.parts = parts.map((p, k) => ({ kind: p[0], v: p[1], k: p[2], x: LX + k * (PW + GAP), y }));
      wide = Math.max(wide, LX + parts.length * (PW + GAP) + 30);
      const end = l.parts.at(-1);
      svg.append(h("path", { class: "belt" + (l.own ? "" : " asleep"), d: `M${LX + 20} ${y + PH / 2}H${end.x + PW - 20}` }), h("path", { class: "chev", d: `M${LX + 20} ${y + PH / 2}H${end.x + PW - 20}` }));
    });
    // A belt from any part that sets off another line.
    all.forEach(l => l.parts.forEach(p => {
      if (p.kind !== "then") return;
      all.forEach(m => m.r.whens.forEach(w => {
        const presses = p.v.target === "screen.button" && p.v.args[1] && (p.v.args[1].text === w.target);
        if (w.target !== p.v.target && !presses) return;
        const s = m.parts[0], x1 = p.x + PW / 2, y1 = p.y + PH, x2 = s.x + 40, down = m.y > l.y, y2 = down ? s.y : s.y + PH, mid = down ? y2 - 26 : y2 + 26;
        const d = `M${x1} ${y1 - 6}V${down ? Math.min(y1 + 26, mid) : y1 + 26}H${x1 < x2 ? x2 - 60 : x1}V${mid}H${x2}V${y2}`;
        svg.append(h("path", { class: "belt link", d, style: { "--c": m.own ? "#2747E8" : c[m.project] || "#2747E8" } }), h("path", { class: "chev", d }));
      }));
    }));
    floor.append(svg);
    all.forEach(l => {
      floor.append(h("button", { class: "lname plain" + (l.own && shop.sel?.line === l.i && !shop.sel.kind ? " sel" : ""), style: { left: LX + "px", top: l.y - 27 + "px", "min-height": "0" }, onclick: () => l.own && select({ line: l.i }) }, l.own ? spaced(l.r.name) : `${spaced(l.r.name)}, from ${net.projects[l.project]?.title || l.project} r${l.revision}`));
      l.parts.forEach(p => {
        const kind = p.kind === "then" ? kindOf(p.v.target) : p.kind, sel = l.own && shop.sel?.line === l.i && shop.sel.kind === p.kind && shop.sel.k === p.k;
        const title = p.kind === "gate" ? "Gate" : spaced(p.v.target), under = p.kind === "gate" ? p.v : p.v.args.map(a => a.kind === "word" ? spaced(a.word) : a.kind === "number" ? a.num : a.text).join(", ");
        const up = shop.open[p.v] !== false;
        const el = h("div", { class: `piece ${p.kind === "gate" ? "gate " + (up ? "open" : "shut") : p.kind}${sel ? " sel" : ""}${l.own ? "" : " locked"}`, tabindex: 0, role: "button", "data-line": l.r.name, "data-kind": p.kind, "data-k": p.k,
          style: { left: p.x + "px", top: p.y + "px", ...(l.own ? {} : { "border-color": c[l.project] }) }, title: p.kind === "gate" ? p.v : null,
          onkeydown: e => { if (!l.own) return; if (e.key === "Enter") select({ line: l.i, kind: p.kind, k: p.k }); if (e.key === "Delete") remove({ line: l.i, kind: p.kind, k: p.k }); } },
          h("i", {}, icon(kind)), h("span", {}, h("b", {}, title), h("small", {}, under)));
        if (p.kind === "gate") el.append(h("button", { class: "lever " + (up ? "" : "plain"), "aria-label": "Open or shut this gate for the test", onpointerdown: e => e.stopPropagation(), onclick: e => { e.stopPropagation(); shop.open[p.v] = !up; draw(); } }, up ? "open" : "shut"));
        if (l.own) drag(el, { line: l.i, kind: p.kind, k: p.k }, () => select({ line: l.i, kind: p.kind, k: p.k }));
        floor.append(el); p.el = el;
      });
    });
    const tall = LY + all.length * LH + 90;
    svg.setAttribute("width", wide); svg.setAttribute("height", tall);
    svg.setAttribute("style", `width:${wide}px;height:${tall}px`);
    floor.style.height = Math.max(460, Math.min(tall, 760)) + "px";
    floor.lines = all;
    drawShelf(); drawInspect(); drawRunner(); drawAloud();
  }

  // Moving parts about. A press that does not move is a click.
  function drag(el, from, click) {
    el.addEventListener("pointerdown", e => {
      if (e.button) return;
      const x0 = e.clientX, y0 = e.clientY; let ghost, mark, spot;
      const move = m => {
        if (!ghost && Math.hypot(m.clientX - x0, m.clientY - y0) < 7) return;
        if (!ghost) { ghost = el.cloneNode(true); ghost.classList.add("ghost"); ghost.classList.remove("sel"); ghost.style.position = "fixed"; document.body.append(ghost); mark = h("div", { class: "drop" }); floor.append(mark); }
        ghost.style.left = m.clientX - 70 + "px"; ghost.style.top = m.clientY - 36 + "px";
        spot = where(m, from.part || from.kind);
        mark.hidden = !spot;
        if (spot) Object.assign(mark.style, { left: spot.x + "px", top: spot.y + "px", width: spot.w + "px", height: PH + 6 + "px" });
      };
      const up = u => {
        removeEventListener("pointermove", move); removeEventListener("pointerup", up); removeEventListener("pointercancel", stop);
        if (!ghost) return click();
        ghost.remove(); mark.remove();
        if (spot) put(from, spot); else if (from.kind && !inFloor(u)) remove(from);
      };
      const stop = () => { removeEventListener("pointermove", move); removeEventListener("pointerup", up); ghost?.remove(); mark?.remove(); };
      addEventListener("pointermove", move); addEventListener("pointerup", up); addEventListener("pointercancel", stop);
    });
  }
  const inFloor = e => { const b = floor.getBoundingClientRect(); return e.clientX > b.left && e.clientX < b.right && e.clientY > b.top && e.clientY < b.bottom; };
  function where(e, kind) {
    if (!inFloor(e)) return null;
    const b = floor.getBoundingClientRect(), x = e.clientX - b.left + floor.scrollLeft, y = e.clientY - b.top + floor.scrollTop;
    const own = floor.lines.filter(l => l.own), l = own.find(l => y > l.y - 32 && y < l.y + PH + 32);
    if (!l || kind === "source") return { line: -1, x: LX, y: LY + own.length * LH - 6, w: PW * 2 };
    const same = l.parts.filter(p => p.kind === (kind === "gate" ? "gate" : "then"));
    const k = same.filter(p => p.x + PW / 2 < x).length, after = same[k - 1] || (kind === "gate" ? l.parts.filter(p => p.kind === "source").at(-1) : l.parts.filter(p => p.kind !== "then").at(-1));
    return { line: l.i, k, x: after.x + PW + 4, y: l.y - 3, w: GAP - 8 };
  }
  function put(from, spot) {
    change(d => {
      let part = from.part, v;
      if (from.kind) {
        const list = d.rules[from.line][{ source: "whens", gate: "given", then: "thens" }[from.kind]];
        if (from.kind === "source" || spot.line < 0 || (from.kind === "then" && spot.line !== from.line && list.length === 1)) return;
        v = list.splice(from.k, 1)[0]; part = from.kind;
        if (spot.line === from.line && spot.k > from.k) spot.k--;
      }
      if (spot.line < 0 || part === "source") {
        let n = d.rules.length + 1; while (d.rules.some(r => r.name === "line_" + n)) n++;
        d.rules.push({ name: "line_" + n, layer: "conscious", because: "", given: part === "gate" ? ["Only if you say so."] : [], whens: [{ target: "something.happened", args: [] }], thens: [NEW_THEN[part] ? NEW_THEN[part]() : NEW_THEN.offer()] });
        shop.sel = { line: d.rules.length - 1, kind: "source", k: 0 };
      } else if (part === "gate") { d.rules[spot.line].given.splice(spot.k, 0, v ?? "Only if you say so."); shop.sel = { line: spot.line, kind: "gate", k: spot.k }; }
      else {
        const add = v ? [v] : part === "signal" ? [{ target: "signal.gain", args: [N(0.75)] }, { target: "signal.fade", args: [N(10)] }, { target: "signal.gate", args: [N(0.5)] }] : [NEW_THEN[part]()];
        d.rules[spot.line].thens.splice(spot.k, 0, ...add); shop.sel = { line: spot.line, kind: "then", k: spot.k };
      }
    });
  }
  function remove(s) {
    change(d => {
      const r = d.rules[s.line];
      if (s.kind === "gate") r.given.splice(s.k, 1);
      else if (s.kind === "then" && r.thens.length > 1) r.thens.splice(s.k, 1);
      else if (s.kind === "source" && r.whens.length > 1) r.whens.splice(s.k, 1);
      else d.rules.splice(s.line, 1);
      shop.sel = null;
    });
  }
  function select(s) { shop.sel = s; draw(); }

  function drawShelf() {
    const d = shop.d;
    shelf.replaceChildren(
      ...d.axioms.map((a, i) => h("span", { class: "ax", style: a.project ? paint(c[a.project] || "#7C86B8") : {} }, a.project ? `${net.projects[a.project]?.title || a.project} r${a.revision}` : `“${a.text}”`,
        h("button", { "aria-label": "Take this axiom away", onclick: () => change(d => { d.axioms.splice(i, 1); }) }, "×"))),
      h("button", { class: "plain", id: "addown", onclick: () => ask("What do you hold to be true?", "", v => change(d => { let n = 1; while (d.axioms.some(a => a.name === "mine" + (n > 1 ? n : ""))) n++; d.axioms.push({ name: "mine" + (n > 1 ? n : ""), text: v.replace(/"/g, "’") }); })) }, "Add your own axiom"),
      net.order.length ? h("select", { id: "stand", style: { width: "auto" }, "aria-label": "Stand on another project", onchange: e => { const p = e.target.value; if (p) change(d => d.axioms.push({ name: slug(p), project: p, revision: net.projects[p].revisions.length })); } },
        h("option", { value: "" }, "Stand on another project…"), net.order.filter(n => n !== d.project && !d.axioms.some(a => a.project === n)).map(n => h("option", { value: n }, `${net.projects[n].title}: ${net.projects[n].about}`))) : "");
  }
  function ask(q, v, then) {
    const i = h("input", { id: "asked", value: v }), f = h("form", { class: "row", onsubmit: e => { e.preventDefault(); if (i.value.trim()) then(i.value.trim()); } }, i, h("button", {}, "Add"));
    shelf.replaceChildren(h("label", { for: "asked", style: { width: "100%" } }, q), f); f.style.width = "100%"; i.style.flex = "1"; i.focus();
  }

  function drawInspect() {
    const s = shop.sel, d = shop.d, r = s && d.rules[s.line];
    if (!r) { inspect.replaceChildren(h("h3", {}, "On the floor"), h("p", { class: "soft small" }, "Drag parts onto a line, or onto empty floor to start a new one. Click a part to change it. Drag it off the floor to take it away.")); return; }
    const set = (fn) => e => { const v = e.target.value; change(d => fn(d.rules[s.line], v)); };
    const field = (id, label, value, fn, more = {}) => [h("label", { for: id }, label), h(more.area ? "textarea" : "input", { id, value, ...more, onchange: set(fn) })];
    let body;
    if (!s.kind) body = [h("h3", {}, "This line"),
      field("rn", "Name", spaced(r.name), (r, v) => { if (slug(v)) r.name = slug(v); }), field("rb", "Why it is there", r.because, (r, v) => { r.because = v.replace(/"/g, "’"); }),
      h("label", { class: "row" }, h("input", { type: "checkbox", id: "rp", checked: r.layer === "public", onchange: e => change(d => { d.rules[s.line].layer = e.target.checked ? "public" : "conscious"; }) }), "Projects that stand on this one get this line too")];
    else if (s.kind === "gate") body = [h("h3", {}, "Gate"), field("g", "Only let it through if…", r.given[s.k], (r, v) => { if (v.trim()) r.given[s.k] = v.replace(/"/g, "’"); }, { area: true }),
      h("p", { class: "small soft" }, "Say it plainly. Two agents will each turn this sentence into code, and if they read it differently you will hear about it.")];
    else {
      const list = s.kind === "source" ? "whens" : "thens", call = r[list][s.k], caught = r.whens.flatMap(w => w.args.filter(a => a.kind === "word").map(a => a.word));
      body = [h("h3", {}, s.kind === "source" ? "What happens" : "What the agents do"),
        field("t", s.kind === "source" ? "The event" : "The action", spaced(call.target), (r, v) => { const w = v.toLowerCase().trim().split(/[^a-z0-9_]+/i).filter(Boolean); if (w.length) r[list][s.k].target = w.length > 1 ? w[0] + "." + w.slice(1).join("_") : w[0] + ".happens"; }),
        s.kind === "source" ? field("a", ["Things it is about ", h("small", {}, "such as: meal, evening")], call.args.map(a => a.word ? spaced(a.word) : argText(a)).join(", "), (r, v) => { r.whens[s.k].args = v.split(",").map(slug).filter(Boolean).map(W); })
          : [call.args.map((a, k) => a.kind === "number" ? field("n" + k, "How much", a.num ?? 0, (r, v) => { r.thens[s.k].args[k] = N(+v || 0); }, { type: "number", step: "any" })
              : a.kind === "text" ? field("x" + k, "Words", a.text, (r, v) => { r.thens[s.k].args[k] = T(v.replace(/"/g, "’")); })
              : field("w" + k, caught.includes(a.word) ? "About" : "Who", spaced(a.word), (r, v) => { if (slug(v)) r.thens[s.k].args[k] = W(slug(v)); }, { list: "groups" })),
            h("datalist", { id: "groups" }, ["members", "founder", "newcomer", "reporter", ...caught].map(x => h("option", { value: x }))),
            h("div", { class: "row", style: { "margin-top": "10px" } }, h("button", { class: "plain", onclick: () => change(d => d.rules[s.line].thens[s.k].args.push(W("members"))) }, "+ who"), h("button", { class: "plain", onclick: () => change(d => d.rules[s.line].thens[s.k].args.push(T("Say this"))) }, "+ words"), h("button", { class: "plain", onclick: () => change(d => d.rules[s.line].thens[s.k].args.push(N(1))) }, "+ number"),
              call.args.length ? h("button", { class: "plain", onclick: () => change(d => d.rules[s.line].thens[s.k].args.pop()) }, "Take the last away") : null)]];
    }
    inspect.replaceChildren(...body.flat(9).filter(Boolean), h("p", { style: { "margin-top": "14px" } }, h("button", { class: "link", onclick: () => remove(s) }, s.kind ? "Take this part away" : "Take this line away")));
  }

  function drawRunner() {
    const events = [...new Set(lines().flatMap(l => l.r.whens.map(w => w.target)))];
    if (!events.includes(shop.event)) shop.event = events[0] || "";
    const w = lines().flatMap(l => l.r.whens).find(w => w.target === shop.event);
    runner.replaceChildren(h("div", { class: "row" },
      h("select", { id: "event", style: { width: "auto" }, "aria-label": "What to send", onchange: e => { shop.event = e.target.value; drawRunner(); } }, events.map(e => h("option", { value: e, selected: e === shop.event }, spaced(e)))),
      (w?.args || []).map((a, k) => h("input", { id: "ew" + k, style: { width: "150px" }, "aria-label": spaced(a.word || ""), value: shop.words[a.word] ?? "the " + spaced(a.word || a.text || ""), oninput: e => { shop.words[a.word] = e.target.value; } })),
      h("button", { id: "run", disabled: !events.length || !!shop.error, onclick: () => run() }, "Send it down the belt"),
      state.machine.model ? h("button", { class: "plain", onclick: () => run(true) }, "Let Haiku read it") : null,
      h("button", { class: "plain", onclick: undo, disabled: !shop.undo.length }, "Undo")));
  }

  async function run(haiku) {
    const w = lines().flatMap(l => l.r.whens).find(w => w.target === shop.event), facts = {};
    lines().forEach(l => l.r.given.forEach(g => { facts[g] = shop.open[g] !== false; }));
    if (haiku) shop.d.facts.forEach(f => { const v = shop.words["fact " + f.name]; if (v != null) facts[f.name] = v; });
    result.textContent = haiku ? "Haiku is reading your rules…" : "";
    let got;
    try { got = await app.post({ do: "try", haiku: !!haiku, text: shop.text, event: [shop.event, ...(w?.args || []).map(a => shop.words[a.word] ?? "the " + spaced(a.word || a.text))], facts }); }
    catch (e) { return app.say(e.message, true); }
    floor.classList.add("moving");
    const still = matchMedia("(prefers-reduced-motion:reduce)").matches, sent = new Set([shop.event]);
    result.replaceChildren(h("b", {}, "The agents would:"));
    for (const l of floor.lines) {
      if (!l.r.whens.some(x => sent.has(x.target))) continue;
      const token = h("div", { class: "token", style: l.own ? {} : { background: c[l.project] } });
      floor.append(token);
      for (const p of l.parts) {
        if (p.kind === "source" && !sent.has(p.v.target)) continue;
        if (p.kind === "then") sent.add(p.v.target);
        const to = `translate(${p.x + PW / 2}px,${p.y + PH + 4}px)`;
        if (!still) await token.animate([{ transform: token.at || to }, { transform: to }], { duration: token.at ? 330 : 1, fill: "forwards", easing: "ease-in-out" }).finished;
        token.at = to; p.el.classList.remove("lit"); void p.el.offsetWidth; p.el.classList.add("lit");
        if (p.kind === "gate" && shop.open[p.v] === false) break;
      }
      token.remove();
    }
    floor.classList.remove("moving");
    got.steps.forEach(s => result.append(h("div", {}, s)));
    if (haiku) result.append(h("div", { class: "small" }, "Haiku’s note: " + got.note));
  }

  const aloud = h("div");
  function drawAloud() {
    aloud.replaceChildren(h("h2", {}, "Read aloud"), ...(shop.tried?.aloud || []).filter(a => a.project === shop.d.project).map(a => h("p", {}, a.says)),
      shop.tried?.open?.length ? h("p", { class: "soft small" }, "Nobody has settled who these are, so whoever reports it will have to name them: ", shop.tried.open.map(spaced).join(", "), ".") : "");
  }

  // Keeping and publishing.
  const drafts = state.ledger.map((e, i) => ({ ...e, i })).filter(e => e.kind === "draft");
  const there = net.projects[shop.d.project], inIt = there && state.me && there.members.some(m => m.id === state.me.id);
  const publish = h("div");
  function askPublish() {
    const p = net.projects[shop.d.project], mine = p?.members.some(m => m.id === state.me.id), next = p && p.revisions.length + 1;
    if (p && !mine) { app.say(`There is already a project called ${shop.d.project}. Change the name in the first line, or join it first.`, true); return; }
    const title = h("input", { id: "ptitle", value: spaced(shop.d.project.replace(/-/g, " ")).replace(/^./, x => x.toUpperCase()) }), about = h("input", { id: "pabout" }), why = h("input", { id: "pwhy" });
    const count = (shop.tried?.aloud || []).some(a => a.counting);
    publish.replaceChildren(h("div", { class: "machine" }, h("h3", {}, p ? `Propose this as revision ${next} of ${p.title}` : "Found this project, in public"),
      p ? null : [h("label", { for: "ptitle" }, "Title"), title, h("label", { for: "pabout" }, "What it is for, in one sentence"), about], h("label", { for: "pwhy" }, "Why"), why,
      h("p", { class: "small" }, "What you sign is copied to other people’s machines. If you leave later, those copies do not come back.", p || count ? "" : " Nobody has said how this project decides, so every member has to agree to a change. Standing on Say it back brings a counting rule with it."),
      h("div", { class: "row" }, h("button", { id: "dopublish", onclick: async () => {
        try {
          const allow = shop.tried.allow;
          if (p) { const d = { ...shop.d, revision: next }; await app.post({ do: "propose", project: p.name, text: toText(d), why: why.value, allow: [...new Set([...p.revisions.at(-1).allow, ...allow])] }); }
          else await app.post({ do: "found", project: shop.d.project, title: title.value, about: about.value || shop.d.axioms.find(a => a.text)?.text || "", why: why.value, text: toText({ ...shop.d, revision: 1 }), allow });
          publish.replaceChildren(); app.say(p ? "Proposed. The others will see it when their machines catch up." : "Founded. Two agents on your machine are writing its code."); await app.load(); location.hash = "#network"; app.open(shop.d.project);
        } catch (e) { app.say(e.message, true); }
      } }, p ? "Propose it" : "Found it"), h("button", { class: "plain", onclick: () => publish.replaceChildren() }, "Not yet"))));
    publish.scrollIntoView({ block: "nearest" });
  }
  root.append(h("h1", {}, "Build what you hold to be true"),
    h("p", { class: "soft" }, "Only you can see this floor. Send something down the belt, open and shut the gates, and change it until it does what you mean."),
    h("div", { class: "row", style: { margin: "14px 0" } }, h("b", {}, "Standing on"), shelf),
    h("div", { class: "shop" },
      h("div", {}, h("h3", {}, "Parts"), Object.entries(PART).map(([k, [a, b]]) => { const el = h("button", { class: "part", id: "part-" + k }, h("i", {}, icon(k)), h("span", {}, a, h("small", {}, b))); drag(el, { part: k }, () => { const line = shop.sel && shop.d.rules[shop.sel.line] && k !== "source" ? shop.sel.line : k === "source" ? -1 : shop.d.rules.length - 1; put({ part: k }, line < 0 ? { line: -1 } : { line, k: k === "gate" ? shop.d.rules[line].given.length : shop.d.rules[line].thens.length }); }); el.addEventListener("keydown", e => { if (e.key === "Enter" || e.key === " ") { e.preventDefault(); put({ part: k }, shop.d.rules.length && k !== "source" ? { line: shop.d.rules.length - 1, k: 0 } : { line: -1 }); } }); return el; })),
      h("div", {}, floor, h("div", { style: { "margin-top": "14px" } }, runner), result, aloud, publish),
      h("div", { class: "side" }, inspect, h("h3", { style: { "margin-top": "26px" } }, "As social.code"), code, wrong,
        h("div", { class: "row" }, h("button", { id: "keep", onclick: async () => { try { const old = drafts.find(e => { try { return e.tag === shop.d.project; } catch { return false; } }); if (old) await app.post({ do: "forget", index: old.i }); await app.post({ do: "keep", kind: "draft", tag: shop.d.project, text: shop.text }); app.say("Kept in your private ledger."); await app.load(); } catch (e) { app.say(e.message, true); } } }, "Keep it private"), h("button", { class: "plain", id: "publish", onclick: askPublish }, inIt ? "Propose it" : "Make it public")),
        drafts.length ? [h("h3", { style: { "margin-top": "26px" } }, "Your drafts"), drafts.map(e => h("p", {}, h("button", { class: "link", onclick: () => { shop.text = e.text; refresh(true); code.value = e.text; } }, spaced(e.tag))))] : null,
        h("p", { style: { "margin-top": "14px" } }, h("button", { class: "link", onclick: () => { openDraft(blank()); refresh(); } }, "Clear the floor and start again")))));
  root.addEventListener("keydown", e => { if ((e.ctrlKey || e.metaKey) && e.key === "z" && !/INPUT|TEXTAREA/.test(e.target.tagName)) { e.preventDefault(); undo(); } });
  refresh();
}
