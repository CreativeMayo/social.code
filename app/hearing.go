package main

// Disputes. The app knows when there is one, and who is in it. It does not know
// what to do about it. Who is called to hear a dispute, how many, who may not
// be, what happens when somebody passes and when it is over are all rules that
// some project has written in social.code and its agents have turned into code:
//
//	rule fill_the_chairs:
//	  @layer public
//	  given "…how to choose, in the project's own words…"
//	  when dispute.stands dispute
//	  then witness.call chosen dispute
//
// The rule is run when a dispute opens, whenever somebody called answers or
// passes, and once a day until it is over. Every machine runs the same released
// code on the same public facts, so every machine names the same people. A
// project gets the rule the way it gets any other: by standing on the project
// that settled it, and by letting its agents call witnesses at all.

import (
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync"
)

const disputeEvent = "dispute.stands"

// What the app states about a dispute. Everything here is already public.
var disputeFacts = []Fact{
	{"members", "a list of the people in this project"},
	{"voters", "a list of the members who have a vote here, because enough others vouched for them or they started it"},
	{"here_before", "a list of the members who had already joined when this dispute opened"},
	{"neighbours", "a list of people who are not in it, but are in a project it stands on or that stands on it"},
	{"parties", "a list of the people the dispute is between. Empty when it is two agents who differ"},
	{"called", "a list of everyone called to this dispute so far, first to last"},
	{"answered", "a list of those who have said how they read it"},
	{"passed", "a list of those who passed"},
	{"gone", "a list of those called who have since left this project and are not a neighbour either, or have left for good"},
	{"heard_before", "a list of everyone who was a witness in an earlier dispute about the same rule in this project"},
	{"silent_days", "for each person called who has neither answered nor passed, how many whole days ago they were called, as an object from person to number"},
	{"last_called", "for each person ever called to another dispute anywhere, how many whole days ago that was, as an object from person to number"},
	{"days_open", "how many whole days this dispute has been open"},
	{"kind", "“words” when two agents read a rule differently, “objection” when somebody did not feel heard, “clash” when two projects’ rules pull against each other"},
}

type Seat struct {
	Who    string `json:"who"`
	Since  int64  `json:"since"`
	Choice string `json:"choice,omitempty"`
	Says   string `json:"says,omitempty"`
	At     int64  `json:"at,omitempty"`
	Let    bool   `json:"let,omitempty"` // let go by the rule
}

type Hearing struct {
	ID       string   `json:"id"`
	Project  string   `json:"project"`
	Revision int      `json:"revision"`
	Kind     string   `json:"kind"`
	Rule     string   `json:"rule,omitempty"`
	About    string   `json:"about,omitempty"` // the objection, if there was one
	Says     string   `json:"says"`
	Options  []string `json:"options"`
	At       int64    `json:"at"`
	State    string   `json:"state"` // open, heard, overtaken
	Closed   int64    `json:"closed,omitempty"`
	Seats    []*Seat  `json:"seats"`
	Asks     string   `json:"asks,omitempty"` // what the rule wants said to a witness
	By       *Because `json:"by,omitempty"`   // the rule that called them
	RunBy    string   `json:"run_by,omitempty"`
	Code     string   `json:"-"`
	Trouble  string   `json:"trouble,omitempty"`
	After    []Step   `json:"after"` // whatever else the rules did
	parties  []string
	ticks    int64
}

// Numbers on these events are read straight from the social.code by every
// machine, and never handed to an agent.
var counted = []string{"reading.proposed", "person.asked"}

func counting(r Rule) bool {
	return !slices.ContainsFunc(r.Whens, func(w Call) bool { return !slices.Contains(counted, w.Target) })
}

func onDispute(r Rule) bool {
	return slices.ContainsFunc(r.Whens, func(w Call) bool { return w.Target == disputeEvent })
}

// setting finds the numbers that a project's rules in force fix for something.
func (n *Network) setting(p *Project, target string) (nums []float64) {
	rules, _ := n.rulesInForce(p.current().Reading)
	for _, r := range rules {
		for _, t := range r.Thens {
			if !counting(r.Rule) || t.Target != target || nums != nil {
				continue
			}
			for _, a := range t.Args {
				if a.Kind == "number" {
					nums = append(nums, a.Num)
				}
			}
		}
	}
	return
}

// hearer finds the code that hears a dispute: the project's own released code
// if it has such a rule. If it has released nothing yet, because its own agents
// are who disagree, the project it takes the rule from hears it instead.
func (n *Network) hearer(p *Project, at int64) (*Project, *Revision, []RuleAt) {
	try := func(q *Project, rev *Revision) []RuleAt {
		if q == nil || rev == nil || rev.Out == nil {
			return nil
		}
		rules, err := n.agentRules(rev.Reading)
		if err != nil || !slices.ContainsFunc(rules, func(r RuleAt) bool { return onDispute(r.Rule) }) {
			return nil
		}
		return rules
	}
	rev := p.running(at)
	if rules := try(p, rev); rules != nil {
		return p, rev, rules
	}
	if rev == nil {
		for _, a := range p.current().Reading.Axioms {
			q, up := n.Projects[a.Project], n.at(a.Project, a.Revision)
			if rules := try(q, up); rules != nil && slices.ContainsFunc(rules, func(r RuleAt) bool { return onDispute(r.Rule) && r.Layer == "public" }) {
				return q, up, rules
			}
		}
	}
	return nil, nil, nil
}

var hearingCache sync.Map

// hear runs the rule on the dispute as it stands, and does what it says.
func (n *Network) hear(p *Project, h *Hearing, at int64) {
	if h.State != "open" {
		return
	}
	q, rev, rules := n.hearer(p, at)
	if q == nil {
		return
	}
	for _, o := range p.Objections { // whoever speaks for the other side is a party too
		for _, t := range o.Tries {
			if o.ID == h.About && !slices.Contains(h.parties, t.By) {
				h.parties = append(h.parties, t.By)
			}
		}
	}
	ago := func(t int64) float64 { return float64((at - t) / day) }
	list := func(ids []string) []any {
		out := []any{}
		for _, id := range ids {
			out = append(out, id)
		}
		return out
	}
	members, neighbours := []string{}, []string{}
	for _, m := range p.Members {
		members = append(members, m.ID)
	}
	for _, name := range n.Order {
		o := n.Projects[name]
		stands := func(x, y *Project) bool {
			return slices.ContainsFunc(x.current().Reading.Axioms, func(a Axiom) bool { return a.Project == y.Name })
		}
		if o == p || !stands(o, p) && !stands(p, o) {
			continue
		}
		for _, m := range o.Members {
			if !slices.Contains(members, m.ID) && !slices.Contains(neighbours, m.ID) {
				neighbours = append(neighbours, m.ID)
			}
		}
	}
	sort.Strings(members)
	sort.Strings(neighbours)
	called, answered, passed, silent, last := []string{}, []string{}, []string{}, map[string]any{}, map[string]any{}
	for _, s := range h.Seats {
		called = append(called, s.Who)
		switch s.Choice {
		case "":
			silent[s.Who] = ago(s.Since)
		case "pass":
			passed = append(passed, s.Who)
		default:
			answered = append(answered, s.Who)
		}
	}
	for _, name := range n.Order {
		for _, x := range n.Projects[name].Hearings {
			for _, s := range x.Seats {
				if d, seen := last[s.Who]; x != h && (!seen || ago(s.Since) < d.(float64)) {
					last[s.Who] = ago(s.Since)
				}
			}
		}
	}
	early := []string{}
	for _, m := range p.Members {
		if m.Since < h.At {
			early = append(early, m.ID)
		}
	}
	sort.Strings(early)
	votes, gone, before := []string{}, []string{}, []string{}
	for id := range n.voters(p, n.policy(p)) {
		votes = append(votes, id)
	}
	sort.Strings(votes)
	for _, id := range called {
		if !slices.Contains(members, id) && !slices.Contains(neighbours, id) {
			gone = append(gone, id)
		}
	}
	for _, x := range p.Hearings {
		for _, s := range x.Seats {
			if x != h && x.At <= h.At && x.Rule == h.Rule && s.Choice != "" && s.Choice != "pass" && !slices.Contains(before, s.Who) {
				before = append(before, s.Who)
			}
		}
	}
	scene := Scene{Event: []any{disputeEvent, h.ID}, Who: func(rule RuleAt, word string) ([]string, bool) {
		groups, ids, known := n.settled(rev.Reading, rule.Home, word), []string{}, false
		if groups == nil {
			groups = []string{word}
		}
		for _, g := range groups {
			some, ok := map[string][]string{"members": members, "neighbours": neighbours, "parties": h.parties, "witnesses": answered, "founder": {p.Founder}}[g]
			ids, known = append(ids, some...), known || ok
		}
		return ids, known
	},
		Facts: map[string]any{"members": list(members), "voters": list(votes), "gone": list(gone), "here_before": list(early), "heard_before": list(before), "neighbours": list(neighbours), "parties": list(h.parties), "called": list(called), "answered": list(answered), "passed": list(passed),
			"silent_days": silent, "last_called": last, "days_open": ago(h.At), "kind": h.Kind}}
	work := rev.Out[q.Agents[0]]
	type result struct {
		steps []Step
		err   error
	}
	key := digest(work.Code, rev.Allow, rev.Text, scene.Event, scene.Facts)
	var res result
	if hit, ok := hearingCache.Load(key); ok {
		res = hit.(result)
	} else {
		res.steps, res.err = Run(work.Code, rules, rev.Allow, scene)
		hearingCache.Store(key, res)
	}
	h.RunBy, h.Trouble = fmt.Sprintf("%s r%d", q.Name, rev.N), ""
	if res.err != nil {
		h.Trouble = res.err.Error()
		return
	}
	closing := false
	for _, s := range res.steps {
		if s.State != "done" {
			h.Trouble = s.State
			continue
		}
		var ids []string
		for _, a := range s.Args {
			raw, _ := json.Marshal(a)
			var some []string
			if json.Unmarshal(raw, &some) == nil {
				ids = append(ids, some...)
			} else if one, ok := a.(string); ok {
				ids = append(ids, one)
			}
		}
		switch s.Action {
		case "witness.call":
			by := s.Because
			h.By = &by
			new := 0
			for _, id := range ids {
				if (slices.Contains(members, id) || slices.Contains(neighbours, id)) && !slices.Contains(called, id) && len(h.Seats) < 60 {
					called = append(called, id)
					h.Seats = append(h.Seats, &Seat{Who: id, Since: at})
					new++
				} else if n.People[id] == nil && id != h.ID {
					h.Asks = id
				}
			}
			if new > 0 {
				n.log(at, p.Name, "", "hearing", h.ID, "%d %s called to hear a dispute, by “%s” in %s", new, map[bool]string{true: "witness", false: "witnesses"}[new == 1], spaced(by.Rule), by.Project)
			}
		case "witness.excuse":
			for _, x := range h.Seats {
				if x.Choice == "" && slices.Contains(ids, x.Who) {
					x.Choice, x.Let, x.At = "pass", true, at
				}
			}
		case "hearing.close":
			closing = true
		default:
			if !slices.ContainsFunc(h.After, func(x Step) bool { return x.String() == s.String() }) {
				h.After = append(h.After, s)
			}
		}
	}
	if closing {
		h.State, h.Closed = "heard", at
		n.log(at, p.Name, "", "heard-out", h.ID, "the witnesses have been heard. What they said settles nothing by itself")
	}
}

func (n *Network) openDispute(p *Project, h *Hearing) {
	if slices.ContainsFunc(p.Hearings, func(x *Hearing) bool { return x.ID == h.ID }) {
		return
	}
	h.Project, h.State, h.Seats, h.After = p.Name, "open", []*Seat{}, []Step{}
	p.Hearings = append(p.Hearings, h)
	n.hear(p, h, h.At)
}

func (n *Network) overtake(p *Project, at int64, moot func(*Hearing) bool) {
	for _, h := range p.Hearings {
		if h.State == "open" && moot(h) {
			h.State, h.Closed = "overtaken", at
		}
	}
}

// disputeWords opens a dispute when two agents have each had a second look and
// still read a rule differently.
func (n *Network) disputeWords(p *Project, rev *Revision, at int64) {
	n.overtake(p, at, func(h *Hearing) bool { return h.Kind == "words" && (h.Revision < rev.N || rev.State == "released") })
	if rev.State != "waiting" || slices.ContainsFunc(p.Agents, func(a string) bool { return rev.Works[a].Tries < 2 && rev.Works[a].Model != "stand-in" }) {
		return
	}
	for _, r := range rev.Reasons {
		if r.Kind != "difference" && r.Kind != "word" {
			continue
		}
		options := []string{}
		for _, a := range p.Agents {
			did := cmpOr(strings.Join(r.Readings[n.name(a)], "; "), "do nothing")
			if !slices.Contains(options, did) {
				options = append(options, did)
			}
		}
		says := r.Says
		if r.Trial != nil && r.Rule != "" {
			says = fmt.Sprintf("the rule “%s” can be read two ways. %s", spaced(r.Rule), r.Trial.Says)
		}
		n.openDispute(p, &Hearing{ID: digest("dispute", p.Name, rev.N, r.Kind, r.Rule, r.Word), Kind: "words", Revision: rev.N, Rule: r.Rule, Says: says, At: at,
			Options: append(options, "neither of those", "the words do not say")})
	}
}

func cmpOr(a, b string) string {
	if a == "" {
		return b
	}
	return a
}

// disputeObjection opens one when somebody was not heard, or says that two
// projects' rules pull against each other.
func (n *Network) disputeObjection(p *Project, o *Objection, at int64) {
	h := &Hearing{ID: digest("dispute", o.ID), Kind: "objection", Revision: p.current().N, Rule: o.Rule, About: o.ID, Says: o.Says, At: at, parties: []string{o.By},
		Options: []string{"the rule should change", "the rule is right as it is", "the words do not say"}}
	if o.Against != nil {
		h.Kind, h.Options = "clash", []string{"follow " + p.Title + " here", "follow " + n.Projects[o.Against.Project].Title + " here", "they do not clash"}
	}
	n.openDispute(p, h)
}

func (h *Hearing) seatOf(id string) *Seat {
	for _, s := range h.Seats {
		if s.Who == id && s.Choice == "" && h.State == "open" {
			return s
		}
	}
	return nil
}

func (n *Network) witness(p *Project, e *Event, hearing, choice, says string) error {
	for _, h := range p.Hearings {
		if h.ID != hearing {
			continue
		}
		s := h.seatOf(e.Author)
		if s == nil {
			return fmt.Errorf("you are not being asked to hear this, or it is over")
		}
		if choice != "pass" && !slices.Contains(h.Options, choice) {
			return fmt.Errorf("answer with one of: %s, or pass", strings.Join(h.Options, " / "))
		}
		s.Choice, s.Says, s.At = choice, says, e.Time
		if choice == "pass" { // no name. The signed statement still shows who, to anyone who looks for it.
			n.log(e.Time, p.Name, "", "pass", e.ID, "a witness passed")
		} else {
			if says != "" {
				says = ": " + says
			}
			n.log(e.Time, p.Name, e.Author, "witness", e.ID, "%s was called as a witness and said “%s”%s", n.name(e.Author), choice, says)
		}
		n.hear(p, h, e.Time)
		return nil
	}
	return fmt.Errorf("there is no such dispute in %s", p.Name)
}
