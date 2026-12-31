package main

// The app on this machine. It only answers this machine: other machines reach
// the /swap door and nothing else.

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"
)

//go:embed ui
var ui embed.FS

func (n *Node) app() http.Handler {
	mux := http.NewServeMux()
	files, _ := fs.Sub(ui, "ui")
	mux.Handle("/", http.FileServerFS(files))
	mux.HandleFunc("GET /api/alive", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "social.code") })
	mux.HandleFunc("GET /api/state", func(w http.ResponseWriter, r *http.Request) { n.reply(w, n.state(r.URL.Query().Get("as"))) })
	mux.HandleFunc("GET /api/look", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, n.look(r.URL.Query().Get("as"), r.URL.Query().Get("project")))
	})
	mux.HandleFunc("GET /api/jobs", func(w http.ResponseWriter, r *http.Request) { n.reply(w, n.network().jobs(n.agents())) })
	mux.HandleFunc("POST /api/do", func(w http.ResponseWriter, r *http.Request) {
		var d Do
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&d); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		out, err := n.do(r.Context(), d)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		n.reply(w, out)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Other web pages must not be able to use the app through the browser.
		host, _, _ := strings.Cut(r.Host, ":")
		if host != "127.0.0.1" && host != "localhost" || r.Method == "POST" && r.Header.Get("X-Social") != "1" {
			http.Error(w, "this only answers the app on this machine", 403)
			return
		}
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'")
		w.Header().Set("Cache-Control", "no-store")
		mux.ServeHTTP(w, r)
	})
}

func (n *Node) reply(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

type Spoken struct {
	Name     string   `json:"name"`
	Project  string   `json:"project"`
	Revision int      `json:"revision"`
	Says     string   `json:"says"`
	Whens    []Call   `json:"whens"`
	Thens    []Call   `json:"thens"`
	Given    []string `json:"given"`
	Because  string   `json:"because"`
	Counting bool     `json:"counting"`
	Groups   []string `json:"groups"` // people a report has to name
	Needs    []string `json:"needs"`  // what a report has to say, as the released code reads it
}

var reNeeds = regexp.MustCompile(`facts\(\s*("(?:[^"\\]|\\.)*"|'(?:[^'\\]|\\.)*')\s*\)`)

// needs finds the facts one rule's code asks for.
func needs(code, rule string) []string {
	out := []string{}
	_, after, ok := strings.Cut(code, `rules["`+rule+`"]`)
	if !ok {
		if _, after, ok = strings.Cut(code, `rules.`+rule); !ok {
			return out
		}
	}
	body, _, _ := strings.Cut(after, "\nrules")
	for _, m := range reNeeds.FindAllStringSubmatch(body, -1) {
		name := strings.Trim(m[1], "'")
		if m[1][0] == '"' {
			json.Unmarshal([]byte(m[1]), &name)
		}
		if !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return out
}

func (net *Network) aloud(r *Reading, code string) []Spoken {
	rules, _ := net.rulesInForce(r)
	out := []Spoken{}
	for _, x := range rules {
		says := x.Aloud(func(w string) []string { return net.settled(r, x.Home, w) })
		groups, caught := []string{}, x.caught()
		for _, t := range x.Thens {
			for _, a := range t.Args {
				if a.Kind != "word" || caught[a.Word] || onDispute(x.Rule) {
					continue
				}
				m := net.settled(r, x.Home, a.Word)
				if m == nil {
					m = []string{a.Word}
				}
				for _, g := range m {
					if !slices.Contains(everyday, g) && !slices.Contains(groups, g) {
						groups = append(groups, g)
					}
				}
			}
		}
		out = append(out, Spoken{x.Name, x.Home.Project, x.Home.Revision, says, x.Whens, x.Thens, x.Given, x.Because, counting(x.Rule), groups, needs(code, x.Name)})
	}
	return out
}

type Public struct {
	Network *Network            `json:"network"`
	Aloud   map[string][]Spoken `json:"aloud"` // by "project revision"
	Open    map[string][]string `json:"open"`
	Facts   map[string][]Fact   `json:"facts"`
	Voters  map[string][]string `json:"voters"`
	Policy  map[string]Policy   `json:"policy"`
	Tallies map[string]Tally    `json:"tallies"`
	Heads   string              `json:"heads"`
}

func (n *Node) public() Public {
	net := n.network()
	out := Public{Network: net, Aloud: map[string][]Spoken{}, Open: map[string][]string{}, Facts: map[string][]Fact{}, Voters: map[string][]string{}, Policy: map[string]Policy{}, Tallies: map[string]Tally{}, Heads: n.store.Heads()}
	for name, p := range net.Projects {
		for _, r := range p.Revisions {
			key := fmt.Sprintf("%s %d", name, r.N)
			code := ""
			if r.Out != nil {
				code = r.Out[p.Agents[0]].Code
			} else if len(p.Agents) > 0 && r.Works[p.Agents[0]] != nil {
				code = r.Works[p.Agents[0]].Code
			}
			out.Aloud[key], out.Open[key] = net.aloud(r.Reading, code), net.openWords(r.Reading)
		}
		for _, prop := range p.Proposals {
			if prop.State == "open" {
				out.Aloud[prop.ID] = net.aloud(prop.reading, "")
				out.Tallies[prop.ID], _ = net.tally(p, prop)
			}
		}
		pol := net.policy(p)
		out.Policy[name], out.Facts[name], out.Voters[name] = pol, net.factsFor(p.current().Reading), []string{}
		for id := range net.voters(p, pol) {
			out.Voters[name] = append(out.Voters[name], id)
		}
		slices.Sort(out.Voters[name])
	}
	return out
}

type State struct {
	Public
	Me         *Person            `json:"me"`
	Characters []string           `json:"characters"` // on this machine. Never leaves it.
	Arriving   map[string][]Shown `json:"arriving"`   // what each project’s own rules say before you join it
	Screen     []Shown            `json:"screen"`     // what the network’s own rules put on my front page
	Mine       []*Happening       `json:"mine"`
	Ledger     []Entry            `json:"ledger"`
	Question   *Question          `json:"question"`
	Ask        *Ask               `json:"ask"`
	Manners    Manners            `json:"manners"`
	Machine    map[string]any     `json:"machine"`
}

// The front page of the app is made by the network. Every time it opens, each
// project you are in is told app.opened, and its released code may put a button,
// a line of text or a list on the page. People change the app by changing rules.
type Shown struct {
	Project string  `json:"project"`
	Rule    Because `json:"rule"`
	Kind    string  `json:"kind"` // screen.button, screen.say or screen.list
	Args    []any   `json:"args"`
	Event   *Call   `json:"event,omitempty"`
}

func (n *Node) screen(net *Network, c *Character, letters []*Happening) []Shown {
	out := []Shown{}
	now := time.UnixMilli(n.now())
	for _, name := range net.Order {
		p := net.Projects[name]
		rev := p.running(net.Now)
		if p.member(c.ID()) == nil || rev == nil {
			continue
		}
		waiting, votes := 0, 0
		for _, h := range letters {
			if h.Report.Project == name && len(h.ForMe) > 0 && !slices.ContainsFunc(h.Answers, func(a Answer) bool { return a.From == c.ID() }) {
				waiting++
			}
		}
		for _, prop := range p.Proposals {
			if _, done := prop.Ballots[c.ID()]; prop.State == "open" && !done {
				votes++
			}
		}
		steps, err := net.play(Report{Project: name, Revision: rev.N, Event: []any{"app.opened"}, Circles: map[string][]string{},
			Facts: map[string]any{"hour": now.Hour(), "weekday": now.Weekday().String(), "letters_waiting": waiting, "votes_waiting": votes}})
		if err != nil {
			continue
		}
		for _, s := range steps {
			if s.State != "done" || !strings.HasPrefix(s.Action, "screen.") || len(s.Args) == 0 {
				continue
			}
			x := Shown{Project: name, Rule: s.Because, Kind: s.Action, Args: s.Args}
			if s.Action == "screen.button" && len(s.Args) > 1 {
				rules, _ := net.agentRules(rev.Reading)
				for _, r := range rules {
					for _, w := range r.Whens {
						if w.Target == s.Args[1] {
							x.Event = &w
						}
					}
				}
			}
			out = append(out, x)
		}
	}
	return out
}

// arriving runs, on the newcomer’s own machine and before anything is signed,
// what a project’s released code does when somebody is about to join.
func (n *Node) arriving(net *Network, c *Character) map[string][]Shown {
	out := map[string][]Shown{}
	for _, name := range net.Order {
		p := net.Projects[name]
		rev := p.running(net.Now)
		if p.member(c.ID()) != nil || rev == nil {
			continue
		}
		members := []string{}
		for _, m := range p.Members {
			members = append(members, m.ID)
		}
		steps, err := net.play(Report{Project: name, Revision: rev.N, Event: []any{"member.arriving"}, Circles: map[string][]string{"arriver": {c.ID()}, "members": members}})
		if err != nil {
			continue
		}
		for _, s := range steps {
			if words := s.words(); words != "" && reaches(s, c.ID()) {
				out[name] = append(out[name], Shown{Project: name, Rule: s.Because, Kind: s.Action, Args: []any{words}})
			}
		}
	}
	return out
}

func (s Step) words() string {
	for _, a := range s.Args {
		if t, ok := a.(string); ok {
			return t
		}
	}
	return ""
}

func (n *Node) state(as string) State {
	s := State{Public: n.public(), Characters: []string{}, Screen: []Shown{}, Mine: []*Happening{}, Ledger: []Entry{}}
	n.mu.Lock()
	for _, c := range n.chars {
		if c.Kind == "person" {
			s.Characters = append(s.Characters, c.Name)
		}
	}
	links := map[string]string{}
	for k, v := range n.link {
		links[k] = v
	}
	s.Machine = map[string]any{"home": n.home, "server": n.config.Server, "links": links, "address": n.addr, "letters": len(n.store.Letters()), "model": hasModel()}
	n.mu.Unlock()
	if c, err := n.as(as); err == nil {
		s.Me = s.Network.People[c.ID()]
		s.Mine = n.happenings(c)
		s.Screen = n.screen(s.Network, c, s.Mine)
		s.Arriving = n.arriving(s.Network, c)
		if ledger, err := c.Ledger(); err == nil {
			s.Ledger = ledger
		}
		q := s.Network.nextQuestion(c.ID(), s.Ledger)
		s.Question = &q
		if asks, m := n.asks(s.Network, c, s.Ledger, false); true {
			s.Manners = m
			if len(asks) > 0 {
				s.Ask = asks[0]
			}
		}
	}
	return s
}

// Do is anything a person can do in the app.
type Do struct {
	As, Do string
	// public
	Name, About, Project, Title, Text, Why, Who string
	Proposal, Choice, Reason, Rule, Says        string
	Objection, Try, Heard                       string
	Allow, Starters                             []string
	Must                                        []Expect
	Event                                       []any
	Facts                                       map[string]any
	Circles                                     map[string][]string
	Days                                        float64
	// private
	Kind, Ask, Tag, Hold, Server string
	Peers                        []string
	Index                        int
	ID                           string
	More                         bool
	Against                      *Because
	Dials                        *Dials
	// agents
	Agent, Model, Answer string
	Revision             int
	Haiku                bool
}

func (n *Node) do(ctx context.Context, d Do) (any, error) {
	ok := map[string]any{"ok": true}
	switch d.Do {
	case "character":
		c, err := n.create(d.Name, d.About, "person")
		if err != nil {
			return nil, err
		}
		return map[string]any{"ok": true, "id": c.ID()}, nil
	case "connect":
		n.mu.Lock()
		n.config.Server, n.config.Peers = strings.TrimSpace(d.Server), d.Peers
		n.link = map[string]string{}
		err := writeFile(n.home+"/config.json", must(json.Marshal(n.config)))
		n.mu.Unlock()
		go n.round()
		return ok, err
	case "submit": // an agent's answer, written outside this program
		body, err := workBody(Job{Project: d.Project, Revision: d.Revision}, d.Model, d.Answer)
		if err != nil {
			return nil, err
		}
		if err := n.publishWork(d.Agent, body); err != nil {
			return nil, err
		}
		if rev := n.network().at(d.Project, d.Revision); rev != nil {
			return map[string]any{"state": rev.State, "reasons": rev.Reasons, "trials": rev.Trials}, nil
		}
		return ok, nil
	case "agents":
		ids, err := n.newAgents()
		return map[string]any{"agents": ids}, err
	case "try":
		return n.try(ctx, d)
	}
	c, err := n.as(d.As)
	if err != nil {
		return nil, err
	}
	net := n.network()
	id := func(who string) string {
		for pid, p := range net.People {
			if p.Name == who && !p.Gone {
				return pid
			}
		}
		return who
	}
	body := map[string]any{"project": d.Project}
	switch d.Do {
	case "found":
		// Check before making agents for a project that cannot start.
		if _, err := net.checkText(d.Text, d.Project, 1); err != nil {
			return nil, err
		}
		if net.Projects[d.Project] != nil {
			return nil, errors.New("that name is taken")
		}
		agents, err := n.newAgents()
		if err != nil {
			return nil, err
		}
		starters := []string{}
		for _, s := range d.Starters {
			starters = append(starters, id(s))
		}
		if d.Allow == nil {
			d.Allow = []string{}
		}
		body = map[string]any{"project": d.Project, "title": d.Title, "about": d.About, "text": d.Text, "why": d.Why, "allow": d.Allow, "agents": agents, "starters": starters}
	case "join", "leave":
	case "vouch":
		body["who"] = id(d.Who)
	case "propose":
		body["text"], body["why"] = d.Text, d.Why
		if d.Allow != nil {
			body["allow"] = d.Allow
		}
	case "ballot":
		body["proposal"], body["choice"], body["reason"] = d.Proposal, d.Choice, d.Reason
	case "object":
		body["proposal"], body["rule"], body["says"] = d.Proposal, d.Rule, d.Says
		if d.Against != nil {
			body["against"] = d.Against
		}
	case "sayback":
		body["objection"], body["text"] = d.Objection, d.Text
	case "heard":
		body["try"], body["heard"] = d.Try, d.Heard
	case "case":
		body["says"], body["event"], body["facts"], body["must"] = d.Says, d.Event, d.Facts, d.Must
		if d.Revision > 0 {
			body["revision"] = d.Revision
		}
	case "uncase":
		body["case"] = d.ID
	case "farewell":
		out, err := n.farewell(c)
		return map[string]any{"ok": true, "taken": out}, err
	case "report":
		h, err := n.report(c, Report{Project: d.Project, Event: d.Event, Facts: d.Facts, Circles: d.Circles, Says: d.Says}, max(d.Days, 0.01))
		if err != nil {
			return nil, err
		}
		return map[string]any{"ok": true, "steps": net.named(shown(h.Steps))}, nil
	case "reply": // to whatever the app last asked
		return ok, n.replyTo(c, d.ID, d.Choice, d.Says)
	case "talk":
		return n.talk(c, d.ID, d.Heard, d.More)
	case "answer":
		return ok, n.answer(c, d.Proposal, d.Choice, d.Says)
	case "keep":
		es, err := c.Ledger()
		if err != nil {
			return nil, err
		}
		if d.Text == "" && d.Hold == "" {
			return nil, errors.New("there is nothing to keep yet")
		}
		if d.Kind == "" {
			d.Kind = "value"
		}
		return ok, c.SaveLedger(append(es, Entry{Kind: d.Kind, At: time.UnixMilli(n.now()).UTC(), Ask: d.Ask, Text: d.Text, Tag: d.Tag, Hold: d.Hold, Dials: d.Dials}))
	case "forget":
		es, err := c.Ledger()
		if err != nil || d.Index < 0 || d.Index >= len(es) {
			return nil, errors.New("there is no such entry")
		}
		return ok, c.SaveLedger(slices.Delete(es, d.Index, d.Index+1))
	default:
		return nil, fmt.Errorf("nothing here is called %q", d.Do)
	}
	e, err := n.sign(c, d.Do, body)
	if err != nil {
		return nil, err
	}
	if d.Do == "propose" { // whoever proposes it means yes, if they have a vote
		n.sign(c, "ballot", map[string]any{"project": d.Project, "proposal": e.ID, "choice": "yes", "reason": ""})
	}
	return map[string]any{"ok": true, "id": e.ID}, nil
}

func (net *Network) named(lines []string) []string {
	out := slices.Clone(lines)
	for i := range out {
		for id, p := range net.People {
			out[i] = strings.ReplaceAll(out[i], id, p.Name)
		}
	}
	return out
}

// try runs a draft nobody else can see, for exploring alone.
func (n *Node) try(ctx context.Context, d Do) (any, error) {
	r, err := Parse(d.Text)
	if err != nil {
		return nil, err
	}
	net := n.network()
	if _, err := net.rulesInForce(r); err != nil {
		return nil, err
	}
	rules, _ := net.agentRules(r)
	allow := []string{}
	for _, x := range rules {
		for _, t := range x.Thens {
			if !slices.Contains(allow, t.Target) {
				allow = append(allow, t.Target)
			}
		}
	}
	rev := &Revision{N: r.Revision, Text: d.Text, Reading: r, Allow: allow, Works: map[string]*Work{}}
	p := &Project{Name: r.Project, Title: r.Project, Revisions: []*Revision{rev}}
	body := net.standIn(p, rev)
	if d.Haiku {
		if !hasModel() {
			return nil, errors.New("there is no key for Claude on this machine, so only the plain stand-in can write code")
		}
		if body, err = askHaiku(ctx, net.job(p, rev, "you")); err != nil {
			return nil, err
		}
	}
	readings := body["readings"].(map[string][]string)
	out := map[string]any{"reading": r, "aloud": net.aloud(r, body["code"].(string)), "open": net.openWords(r), "facts": net.factsFor(r), "allow": allow, "code": body["code"], "note": body["note"], "readings": readings}
	holds := []string{}
	if body["model"] == "stand-in" {
		for _, x := range rules {
			if len(d.Event) == 0 || slices.ContainsFunc(x.Whens, func(w Call) bool { return w.Target == d.Event[0] }) {
				holds = append(holds, x.Given...)
			}
		}
	}
	out["holds"] = holds
	if len(d.Event) > 0 {
		steps, err := Run(body["code"].(string), rules, allow, Scene{Event: d.Event, Facts: d.Facts, Who: net.trialWho(r, &Work{Readings: readings})})
		if err != nil {
			return nil, err
		}
		out["steps"], out["raw"] = shown(steps), steps
	}
	return out, nil
}

// look says what is going on in plain text, for the command line.
func (n *Node) look(as, project string) string {
	var b strings.Builder
	s := n.state(as)
	net := s.Network
	say := func(f string, a ...any) { fmt.Fprintf(&b, f+"\n", a...) }
	date := func(t int64) string { return time.UnixMilli(t).UTC().Format("Mon 2 Jan 15:04") }
	say("It is %s. %d public statements, fingerprint %s.", date(net.Now), net.Count, s.Heads)
	if s.Me == nil {
		say("Nobody lives on this machine yet.")
		return b.String()
	}
	if project != "" {
		p := net.Projects[project]
		if p == nil {
			return "There is no project called " + project + ".\n"
		}
		cur := p.current()
		run := "nothing yet"
		if r := p.running(net.Now); r != nil {
			run = fmt.Sprintf("revision %d", r.N)
		}
		names := []string{}
		for _, m := range p.Members {
			v := ""
			if !slices.Contains(s.Voters[project], m.ID) {
				v = fmt.Sprintf(" (no vote yet, %d vouched)", len(m.Vouched))
			}
			names = append(names, net.name(m.ID)+v)
		}
		say("\n%s: %s\nIn it: %s. Newest revision %d, %s. Running: %s.\n\n%s", p.Title, p.About, strings.Join(names, ", "), cur.N, cur.State, run, cur.Text)
		say("What its agents may do: %s", strings.Join(cur.Allow, ", "))
		for _, x := range s.Aloud[fmt.Sprintf("%s %d", project, cur.N)] {
			say("- %s (%s r%d): %s", x.Name, x.Project, x.Revision, x.Says)
		}
		for _, a := range p.Agents {
			if w := cur.Works[a]; w != nil {
				say("Agent %s (%s) says: %s", net.name(a), w.Model, w.Note)
			}
		}
		for _, c := range p.Cases {
			say("Case by %s, from revision %d: %s (id %s)", net.name(c.By), c.From, c.Says, c.ID)
		}
		return b.String()
	}
	say("You are %s.\n\nON YOUR FRONT PAGE", s.Me.Name)
	for _, x := range s.Screen {
		say("- [%s] %s %s", x.Project, x.Kind, must(json.Marshal(x.Args)))
	}
	say("\nPROJECTS")
	for _, name := range net.Order {
		p := net.Projects[name]
		in := "not in it"
		if m := p.member(s.Me.ID); m != nil {
			in = "in it, with a vote"
			if !slices.Contains(s.Voters[name], s.Me.ID) {
				in = fmt.Sprintf("in it, no vote yet (%d vouched for you)", len(m.Vouched))
			}
		}
		say("- %s r%d, %s. You are %s. %s", name, p.current().N, p.current().State, in, p.About)
	}
	say("\nWAITING FOR PEOPLE TO SETTLE")
	for _, name := range net.Order {
		rev := net.Projects[name].current()
		if rev.State != "waiting" {
			continue
		}
		for _, r := range rev.Reasons {
			say("- %s r%d, rule %s: %s", name, rev.N, r.Rule, r.Says)
			if r.Trial != nil {
				say("    tried with %s %s", must(json.Marshal(r.Trial.Event)), must(json.Marshal(r.Trial.Facts)))
			}
			for who, did := range r.Readings {
				say("    %s: %s", who, strings.Join(did, "; "))
			}
		}
	}
	for name, words := range s.Arriving {
		for _, w := range words {
			say("- if you were to join %s, first: %s (%s, from %s r%d)", name, w.Args[0], spaced(w.Rule.Rule), w.Rule.Project, w.Rule.Revision)
		}
	}
	say("\nPROPOSALS OPEN")
	for _, name := range net.Order {
		p := net.Projects[name]
		for _, prop := range p.Proposals {
			if prop.State != "open" {
				continue
			}
			t := s.Tallies[prop.ID]
			mine := "you have not answered"
			if p.member(s.Me.ID) == nil {
				mine = "you are not in it"
			}
			if v, ok := prop.Ballots[s.Me.ID]; ok {
				mine = "you said " + v.Choice
			}
			say("- %s r%d by %s, %s. Why: %s\n  id %s. %d yes, needs %s; %s.\n%s", name, prop.Revision, net.name(prop.By), date(prop.At), prop.Why, prop.ID, t.Yeses, t.Needs, mine, changes(p.current().Text, prop.Text))
		}
		for _, o := range p.Objections {
			if strings.HasPrefix(o.State, "not") && net.Now-o.At < 21*day {
				say("- CLOSED UNHEARD in %s, %s, %s: %s", name, net.name(o.By), date(o.At), o.Says)
			}
			if o.State != "open" {
				continue
			}
			say("- OBJECTION in %s by %s, %s: %s (id %s, about proposal %s rule %s)", name, net.name(o.By), date(o.At), o.Says, o.ID, o.Proposal, o.Rule)
			for _, t := range o.Tries {
				if t.Heard == "yes" && t.By != o.By {
					say("    They have been heard. What is missing is a better sentence, if anyone has one.")
				}
				h := t.Heard
				if h == "" {
					h = "not answered yet"
				}
				say("    %s said it back: %s (try id %s, heard: %s)", net.name(t.By), t.Text, t.ID, h)
			}
		}
	}
	for _, name := range net.Order {
		for _, h := range net.Projects[name].Hearings {
			if h.By == nil {
				say("- DISPUTE in %s about %s, %s. No rule running there calls anyone. %s", name, h.Rule, h.State, h.Trouble)
				continue
			}
			say("- DISPUTE in %s about %s, %s, called by %s (run by %s): %s", name, h.Rule, h.State, h.By.Rule, h.RunBy, h.Says)
			for _, x := range h.Seats {
				if x.Choice != "" && x.Choice != "pass" && h.seatOf(s.Me.ID) != nil {
					say("    a witness has answered. You will see it once you have.")
				} else if x.Choice != "" && x.Choice != "pass" {
					say("    %s: %s. %s", net.name(x.Who), x.Choice, x.Says)
				}
			}
		}
	}
	say("\nTHE APP IS ASKING YOU")
	switch {
	case s.Manners.Hushed != "":
		say("Nothing now. %s", s.Manners.Hushed)
	case s.Ask != nil:
		say("%s\n%s\n%s", s.Ask.Title, s.Ask.Says, s.Ask.More)
		for _, x := range s.Ask.Choices {
			say("    %s: %s", x.Key, x.Says)
		}
		say("  Why you: %s\n  Answer with {\"do\":\"reply\",\"id\":%q,\"choice\":\"1\",\"says\":\"...\"}, or choice \"skip\".", s.Ask.Why, s.Ask.ID)
	}
	say("\nLETTERS TO YOU")
	for _, h := range s.Mine {
		mark := ""
		if len(h.ForMe) > 0 {
			mark = "  <- something here is for you"
		}
		say("- %s: %s reported %s in %s. %s (id %s, thrown away %s)%s", date(h.At), net.name(h.From), must(json.Marshal(h.Report.Event)), h.Report.Project, h.Report.Says, h.ID, date(h.Expires), mark)
		for _, l := range net.named(shown(h.Steps)) {
			say("    agents: %s", l)
		}
		for _, a := range h.Answers {
			say("    %s answered %s %s", net.name(a.From), a.Choice, a.Says)
		}
	}
	say("\nRECENTLY")
	for _, l := range net.Log[max(0, len(net.Log)-14):] {
		say("- %s %s: %s", date(l.At), l.Project, l.Says)
	}
	say("\nYOUR PRIVATE LEDGER has %d entries.", len(s.Ledger))
	return b.String()
}

// changes shows which lines a proposal takes out and puts in.
func changes(old, new string) string {
	a, b := strings.Split(strings.TrimSpace(old), "\n"), strings.Split(strings.TrimSpace(new), "\n")
	var out []string
	for _, l := range a {
		if !slices.Contains(b, l) {
			out = append(out, "  - "+l)
		}
	}
	for _, l := range b {
		if !slices.Contains(a, l) {
			out = append(out, "  + "+l)
		}
	}
	return strings.Join(out, "\n")
}
