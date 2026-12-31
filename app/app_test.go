package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"time"
)

// A little world: several machines, no server, everything in temporary folders.
type world struct {
	t     *testing.T
	nodes map[string]*Node
	clock string
}

func newWorld(t *testing.T, names ...string) *world {
	w := &world{t, map[string]*Node{}, t.TempDir() + "/clock"}
	os.WriteFile(w.clock, []byte("0"), 0o600)
	for _, name := range names {
		n, err := openNode(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		n.clock = w.clock
		if _, err := n.create(name, "", "person"); err != nil {
			t.Fatal(err)
		}
		w.nodes[name] = n
	}
	return w
}

func (w *world) sync() {
	for range 2 {
		for _, a := range w.nodes {
			for _, b := range w.nodes {
				if a != b {
					b.store.Add(a.store.All()...)
					b.store.AddLetters(b.now(), a.store.Letters()...)
				}
			}
		}
	}
}

func (w *world) later(days float64) {
	raw, _ := os.ReadFile(w.clock)
	var ms int64
	fmt.Sscan(string(raw), &ms)
	os.WriteFile(w.clock, []byte(fmt.Sprint(ms+int64(days*float64(day)))), 0o600)
}

func (w *world) do(who string, body string) string {
	w.t.Helper()
	var d Do
	if err := json.Unmarshal([]byte(body), &d); err != nil {
		w.t.Fatal(err)
	}
	out, err := w.nodes[who].do(w.t.Context(), d)
	if err != nil {
		w.t.Fatalf("%s: %s: %v", who, body, err)
	}
	w.sync()
	time.Sleep(2 * time.Millisecond)
	if m, ok := out.(map[string]any); ok && m["id"] != nil {
		return m["id"].(string)
	}
	return ""
}

func (w *world) found(who, name, text, allow string) {
	w.t.Helper()
	w.do(who, string(must(json.Marshal(map[string]any{"do": "found", "project": name, "text": text, "allow": strings.Fields(allow)}))))
}

func (w *world) code(who, project string, revision int, codes ...string) {
	w.t.Helper()
	n := w.nodes[who]
	for i, a := range n.network().Projects[project].Agents {
		code := codes[min(i, len(codes)-1)]
		trials := []Trial{{"a dispute opens", []any{disputeEvent, "d"}, map[string]any{"members": []any{"ana", "bo", "cy", "di"}, "parties": []any{"ana"}, "called": []any{}, "passed": []any{}, "answered": []any{}}}, {"Pip breaks", []any{"thing.breaks"}, map[string]any{}}}
		if err := n.publishWork(a, map[string]any{"project": project, "revision": revision, "model": "stand-in", "code": code, "note": "", "readings": map[string][]string{}, "trials": trials}); err != nil {
			w.t.Fatal(err)
		}
	}
	w.sync()
}

const chairsText = `project chairs revision 1
rule fill:
  @layer public
  given "Keep two chairs filled by lot, never with a party."
  when dispute.stands dispute
  then witness.call chosen "How do the words read to you?"
rule finish:
  @layer public
  given "Once two have answered."
  when dispute.stands dispute
  then hearing.close dispute
`
const chairsCode = `rules["fill"] = (event, facts, act) => {
  const free = facts("members").filter(p => !facts("parties").includes(p) && !facts("called").includes(p));
  const need = 2 + facts("passed").length - facts("called").length;
  act("witness.call", draw(free).slice(0, Math.max(0, need)), "How do the words read to you?");
};
rules["finish"] = (event, facts, act) => { if (facts("answered").length >= 2) act("hearing.close", event[1]); };
`
const witnessing = "witness.call hearing.close "

// The rule for witnesses lives in one project. Another takes it by standing on
// it, and allowing it. The app itself has no idea how many chairs there are.
func TestWitnessesAreCalledByAnotherProjectsRule(t *testing.T) {
	w := newWorld(t, "Ana", "Bo", "Cy", "Di")
	w.found("Bo", "chairs", chairsText, witnessing)
	w.code("Bo", "chairs", 1, chairsCode)
	w.found("Ana", "shed", "project shed revision 1\naxiom w from chairs revision 1\nrule tell:\n  when thing.breaks\n  then notice.send members\n", witnessing+"notice.send")
	w.code("Ana", "shed", 1, chairsCode+`rules["tell"] = (e, f, act, who) => act("notice.send", who("members"));`)
	for _, who := range []string{"Bo", "Cy", "Di"} {
		w.do(who, `{"do":"join","project":"shed"}`)
	}
	net := w.nodes["Cy"].network()
	if s := net.Projects["shed"].current(); s.State != "released" {
		t.Fatalf("shed is %s: %+v", s.State, s.Reasons)
	}
	w.do("Ana", `{"do":"object","project":"shed","rule":"tell","says":"Everyone, every time?"}`)
	w.later(8) // nobody says it back
	seats := func(on string) []string {
		out := []string{}
		n := w.nodes[on].network()
		for _, h := range n.Projects["shed"].Hearings {
			for _, s := range h.Seats {
				out = append(out, n.name(s.Who))
			}
		}
		return out
	}
	first := seats("Ana")
	if len(first) != 2 || slices.Contains(first, "Ana") {
		t.Fatalf("two people who are not a party should be called, got %v", first)
	}
	for on := range w.nodes {
		if !slices.Equal(seats(on), first) {
			t.Errorf("%s's machine called %v, not %v", on, seats(on), first)
		}
	}
	// One passes, the third is called by the same rule, and two answers end it.
	id := w.nodes["Ana"].network().Projects["shed"].Hearings[0].ID
	w.do(first[0], `{"do":"reply","id":"witness `+id+`","choice":"skip"}`)
	now := seats("Di")
	if len(now) != 3 {
		t.Fatalf("somebody passed, so a third should be called: %v", now)
	}
	for _, who := range now[1:] {
		w.do(who, `{"do":"reply","id":"witness `+id+`","choice":"1","says":"It should only go to whoever uses it."}`)
	}
	h := w.nodes["Bo"].network().Projects["shed"].Hearings[0]
	if h.State != "heard" || h.By.Project != "chairs" || h.RunBy != "shed r1" {
		t.Errorf("got %+v", h)
	}
	for _, l := range w.nodes["Bo"].network().Log {
		if l.Kind == "pass" && l.Who != "" {
			t.Error("the log names somebody who passed")
		}
	}
}

func TestStandingOnTheRuleIsNotEnough(t *testing.T) {
	w := newWorld(t, "Ana", "Bo")
	w.found("Bo", "chairs", chairsText, witnessing)
	w.code("Bo", "chairs", 1, chairsCode)
	w.found("Ana", "shed", "project shed revision 1\naxiom w from chairs revision 1\n", "")
	w.code("Ana", "shed", 1, chairsCode)
	rev := w.nodes["Ana"].network().Projects["shed"].current()
	if rev.State != "waiting" || rev.Reasons[0].Kind != "not-allowed" {
		t.Errorf("an axiom from elsewhere widened what the agents may do: %s %+v", rev.State, rev.Reasons)
	}
}

// When a project's own two agents are who disagree, and nothing of its own is
// running, the project it took the rule from hears it. When it is the witness
// rule itself that is disputed, the last released version of it does.
func TestWhoHearsADisputeAboutTheRuleItself(t *testing.T) {
	w := newWorld(t, "Ana", "Bo", "Cy", "Di")
	w.found("Bo", "chairs", chairsText, witnessing)
	w.code("Bo", "chairs", 1, chairsCode)
	w.found("Ana", "shed", "project shed revision 1\naxiom w from chairs revision 1\nrule tell:\n  given \"Only if it matters.\"\n  when thing.breaks\n  then notice.send members\n", witnessing+"notice.send")
	for _, who := range []string{"Cy", "Di"} {
		w.do(who, `{"do":"join","project":"shed"}`)
		w.do(who, `{"do":"join","project":"chairs"}`)
	}
	w.code("Ana", "shed", 1, chairsCode+`rules["tell"] = (e, f, act, who) => act("notice.send", who("members"));`, chairsCode+`rules["tell"] = () => {};`)
	h := w.nodes["Cy"].network().Projects["shed"].Hearings
	if len(h) != 1 || h[0].RunBy != "chairs r1" || len(h[0].Seats) != 2 {
		t.Fatalf("chairs should hear it for shed: %+v", h)
	}
	w.do("Bo", string(must(json.Marshal(map[string]any{"do": "propose", "project": "chairs", "why": "three", "text": strings.NewReplacer("revision 1", "revision 2", "two chairs", "three chairs").Replace(chairsText)}))))
	w.code("Bo", "chairs", 2, chairsCode, strings.Replace(chairsCode, "2 + facts", "3 + facts", 1))
	p := w.nodes["Di"].network().Projects["chairs"]
	if p.current().N != 2 || p.current().State != "waiting" || len(p.Hearings) != 1 || p.Hearings[0].RunBy != "chairs r1" || len(p.Hearings[0].Seats) != 2 {
		t.Errorf("revision 1 should hear the dispute about revision 2: %+v %+v", p.current().Reasons, p.Hearings)
	}
}

func TestDrawIsTheSameHoweverTheListComes(t *testing.T) {
	rules := []RuleAt{{Rule: Rule{Name: "r", Whens: []Call{{Target: "e"}}, Thens: []Call{{Target: "a"}}}}}
	run := func(code string) string {
		steps, err := Run(`rules["r"]=(e,f,act)=>{`+code+`}`, rules, []string{"a"}, Scene{Event: []any{"e", "seed"}})
		if err != nil {
			t.Fatal(err)
		}
		return fmt.Sprint(steps[0].Args...)
	}
	a := run(`act("a", draw(["x","y","z","w"].filter(p => p !== "y")).slice(0,2))`)
	b := run(`act("a", draw(["w","z","y","x"]).filter(p => p !== "y").slice(0,2))`)
	if a != b {
		t.Errorf("%s and %s", a, b)
	}
}

func TestCodeCannotReachOut(t *testing.T) {
	rules := []RuleAt{{Rule: Rule{Name: "r", Whens: []Call{{Target: "e"}}, Thens: []Call{{Target: "a"}}}}}
	for _, code := range []string{`Date.now()`, `Math.random()`, `eval("1")`, `new Function("1")()`, `(()=>{}).constructor("return 1")()`, `require("fs")`, `fetch("x")`, `for(;;){}`} {
		if _, err := Run(`rules["r"]=(e,f,act)=>{ `+code+` }`, rules, []string{"a"}, Scene{Event: []any{"e"}}); err == nil {
			t.Errorf("%s was allowed", code)
		}
	}
	steps, _ := Run(`rules["r"]=(e,f,act)=>{ act("b"); act("a"); }`, rules, []string{}, Scene{Event: []any{"e"}})
	for _, s := range steps {
		if !strings.HasPrefix(s.State, "refused") {
			t.Errorf("%v got through", s)
		}
	}
}

func TestChangedStatementsAreRefused(t *testing.T) {
	w := newWorld(t, "Ana")
	es := w.nodes["Ana"].store.All()
	other, _ := openStore("")
	bad := *es[0]
	bad.Body = json.RawMessage(strings.Replace(string(bad.Body), "Ana", "Eve", 1))
	if n, _ := other.Add(&bad); n != 0 {
		t.Error("a changed statement was kept")
	}
	if n, err := other.Add(es...); n != 1 || err != nil {
		t.Error(n, err)
	}
	c := w.nodes["Ana"].chars[0]
	second := &Store{chains: map[string][]*Event{}, letters: map[string]*Letter{}, forked: map[string]string{}}
	second.Sign(c, 5, "hello", map[string]any{"name": "Two faces"})
	if _, err := other.Add(second.All()...); err == nil || other.forked[c.ID()] == "" {
		t.Error("two different first statements by one key went unnoticed")
	}
}

func TestLettersAreSealedAndThrownAway(t *testing.T) {
	w := newWorld(t, "Ana", "Bo", "Cy")
	ana, bo, cy := w.nodes["Ana"], w.nodes["Bo"], w.nodes["Cy"]
	l, err := ana.send(ana.chars[0], map[string]bool{bo.chars[0].ID(): true}, 1, Report{Says: "the spare is under the pot"})
	if err == nil {
		w.sync()
	} else {
		w.sync()
		if l, err = ana.send(ana.chars[0], map[string]bool{bo.chars[0].ID(): true}, 1, Report{Says: "the spare is under the pot"}); err != nil {
			t.Fatal(err)
		}
	}
	w.sync()
	l, _ = ana.send(ana.chars[0], map[string]bool{bo.chars[0].ID(): true}, 1, Report{Says: "the spare is under the pot"})
	var r Report
	if !l.open(bo.chars[0], &r) || r.Says == "" || l.open(cy.chars[0], &r) || strings.Contains(string(must(json.Marshal(l))), "spare") {
		t.Error("only Bo should be able to read it")
	}
	w.sync()
	w.later(2)
	cy.store.Bin(cy.now())
	if len(cy.store.Letters()) != 0 {
		t.Error("it should be gone")
	}
	if n, _ := cy.store.AddLetters(cy.now(), l); n != 0 {
		t.Error("it came back")
	}
}

// With no server at all, machines still catch up with each other.
func TestMachinesCatchUpWithoutAServer(t *testing.T) {
	w := newWorld(t, "Ana", "Bo", "Cy")
	var at []string
	ring := []*Node{w.nodes["Ana"], w.nodes["Bo"], w.nodes["Cy"]}
	for _, n := range ring {
		s := httptest.NewServer(http.HandlerFunc(n.serveSwap))
		defer s.Close()
		at = append(at, s.URL)
	}
	for i, n := range ring { // each knows only one other
		n.config.Peers = []string{at[(i+1)%len(at)]}
	}
	for range 3 {
		for _, n := range ring {
			n.round()
		}
	}
	marks := map[string]bool{}
	for _, n := range w.nodes {
		marks[n.store.Heads()] = true
	}
	if len(marks) != 1 || len(w.nodes["Ana"].network().People) != 3 {
		t.Errorf("they hold different things: %v", marks)
	}
}

func TestAskingIsLimitedByTheGentlestProject(t *testing.T) {
	w := newWorld(t, "Ana")
	manners := func(name string, most, from, to int) {
		w.found("Ana", name, fmt.Sprintf("project %s revision 1\nrule asking:\n  when person.asked\n  then ask.most %d\n  then ask.quiet %d %d\n", name, most, from, to), "")
	}
	manners("loud", 9, 23, 6)
	manners("soft", 1, 21, 9)
	n := w.nodes["Ana"]
	c := n.chars[0]
	m := n.network().manners(c.ID())
	if m.Most != 1 || m.Quiet != [2]int{21, 9} || !m.quietAt(3) || !m.quietAt(21) || m.quietAt(12) {
		t.Fatalf("%+v", m)
	}
	first, _ := n.talk(c, "", "", true)
	after, err := n.talk(c, first.ID, "skip", true)
	if err != nil || !after.Done {
		t.Errorf("one a day means one: %+v %v", after, err)
	}
	next, _ := n.talk(c, "", "", true)
	if next.ID == first.ID || next.ID == "" {
		t.Error("asking for one more should give a different question")
	}
	late, _ := n.talk(c, first.ID, "yes", true)
	if late.ID == first.ID || !strings.Contains(late.Say, "gone") {
		t.Error("an answer landed on a question nobody heard")
	}
}

func TestAValueBecomesAnAxiom(t *testing.T) {
	w := newWorld(t, "Ana")
	n := w.nodes["Ana"]
	c := n.chars[0]
	q, _ := n.talk(c, "", "", true)
	then, err := n.talk(c, q.ID, "I go round with soup and say nothing clever about it.", true)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(then.ID, "hold ") {
		then, _ = n.talk(c, "", "", true)
	}
	if _, err := n.talk(c, then.ID, "Turning up beats advice.", true); err != nil {
		t.Fatal(err)
	}
	es, _ := c.Ledger()
	if !slices.ContainsFunc(es, func(e Entry) bool { return e.Hold == "Turning up beats advice." }) {
		t.Errorf("%+v", es)
	}
	if strings.Contains(string(must(json.Marshal(n.store.All()))), "soup") {
		t.Error("a private answer went into the public record")
	}
}

func TestAnUnclearAnswerIsNotGuessed(t *testing.T) {
	w := newWorld(t, "Ana", "Bo")
	w.found("Ana", "tea", "project tea revision 1\nrule pour:\n  when kettle.boils\n  then cup.fill members\n", "cup.fill")
	w.do("Ana", `{"do":"object","project":"tea","rule":"pour","says":"Everyone?"}`)
	o := w.nodes["Ana"].network().Projects["tea"].Objections[0].ID
	w.do("Bo", `{"do":"join","project":"tea"}`)
	w.do("Bo", `{"do":"sayback","project":"tea","objection":"`+o+`","text":"You mean not the ones who hate tea."}`)
	n := w.nodes["Ana"]
	q, _ := n.talk(n.chars[0], "", "", true)
	if !strings.HasPrefix(q.ID, "heard ") {
		t.Fatal(q)
	}
	if again, _ := n.talk(n.chars[0], q.ID, "well, one of those maybe", true); again.ID != q.ID || !strings.Contains(again.Say, "catch") {
		t.Errorf("%+v", again)
	}
	n.talk(n.chars[0], q.ID, "yes", true)
	if n.network().Projects["tea"].Objections[0].Tries[0].Heard != "yes" {
		t.Error("a plain yes should count")
	}
}

func TestAPublicAnswerIsReadBackBeforeItIsSigned(t *testing.T) {
	w := newWorld(t, "Ana", "Bo")
	w.found("Ana", "tea", "project tea revision 1\nrule pour:\n  when kettle.boils\n  then cup.fill members\n", "cup.fill")
	w.do("Bo", `{"do":"join","project":"tea"}`)
	w.do("Bo", `{"do":"propose","project":"tea","why":"Pour for anyone.","text":"project tea revision 2\nrule pour:\n  when kettle.boils\n  then cup.fill person\n"}`)
	n := w.nodes["Ana"]
	q, _ := n.talk(n.chars[0], "", "", true)
	if !strings.HasPrefix(q.ID, "decide ") {
		t.Fatal(q)
	}
	vote := func() Ballot { return n.network().Projects["tea"].Proposals[0].Ballots[n.chars[0].ID()] }
	n.talk(n.chars[0], q.ID, "no", true)
	if vote().Choice != "" {
		t.Fatal("signed without reading it back")
	}
	back, _ := n.talk(n.chars[0], q.ID, "I only have four cups.", true)
	if !strings.Contains(back.Say, "four cups") || vote().Choice != "" {
		t.Fatal(back.Say, vote())
	}
	n.talk(n.chars[0], q.ID, "sign it", true)
	if v := vote(); v.Choice != "no" || v.Reason != "I only have four cups." {
		t.Error(v)
	}
}

func TestPocketDoorNeedsItsKey(t *testing.T) {
	w := newWorld(t, "Ana")
	n := w.nodes["Ana"]
	key, _ := n.pocketKey()
	s := httptest.NewServer(n.pocket(key, "Ana"))
	defer s.Close()
	for path, want := range map[string]int{"/" + key + "/talk": 200, "/wrong/talk": 404, "/" + key + "/api/state": 404, "/api/do": 404} {
		resp, err := s.Client().Post(s.URL+path, "application/json", strings.NewReader(`{}`))
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != want && !(want == 404 && resp.StatusCode == 405) {
			t.Errorf("%s gave %d", path, resp.StatusCode)
		}
	}
}

// Whoever objected and then agreed they were heard is not written down as unheard.
func TestHeardStaysHeardWhenTimeRunsOut(t *testing.T) {
	w := newWorld(t, "Ana", "Bo")
	w.found("Ana", "tea", "project tea revision 1\nrule pour:\n  when kettle.boils\n  then cup.fill members\n", "cup.fill")
	o := w.do("Bo", `{"do":"object","project":"tea","rule":"pour","says":"Everyone?"}`)
	try := w.do("Ana", `{"do":"sayback","project":"tea","objection":"`+o+`","text":"You mean not the ones who hate tea."}`)
	w.do("Bo", `{"do":"heard","project":"tea","try":"`+try+`","heard":"yes"}`)
	w.later(8)
	if p := w.nodes["Bo"].network().Projects["tea"]; p.Objections[0].State != "heard" || len(p.Hearings) != 0 {
		t.Errorf("%s, %d disputes", p.Objections[0].State, len(p.Hearings))
	}
}

// What a project’s rules say to a newcomer is said before anything is signed.
func TestTheWarningComesBeforeJoining(t *testing.T) {
	w := newWorld(t, "Ana", "Bo")
	w.found("Ana", "tea", "project tea revision 1\nrule warn:\n  when member.arriving\n  then warning.show arriver \"The cups do not come back.\"\n", "warning.show")
	w.code("Ana", "tea", 1, `rules["warn"] = (event, facts, act, who) => { act("warning.show", who("arriver"), "The cups do not come back."); };`)
	n := w.nodes["Bo"]
	said := n.state("Bo").Arriving["tea"]
	if len(said) != 1 || said[0].Args[0] != "The cups do not come back." {
		t.Fatal(said)
	}
	w.do("Bo", `{"do":"join","project":"tea"}`)
	if len(n.state("Bo").Arriving["tea"]) != 0 {
		t.Error("still warned after joining")
	}
}
