package main

// Works out the whole network from the public chains. There is no other record.
// Every machine that holds the same statements reaches the same answer.

import (
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"slices"
	"sort"
	"strings"
	"sync"
)

const day = int64(24 * 60 * 60 * 1000)

type Person struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	About string `json:"about"`
	Kind  string `json:"kind"`
	Box   string `json:"box"`
	Gone  bool   `json:"gone"`
}

type Work struct {
	ID       string              `json:"id"`
	By       string              `json:"by"`
	At       int64               `json:"at"`
	Model    string              `json:"model"`
	Readings map[string][]string `json:"readings"`
	Code     string              `json:"code"`
	Note     string              `json:"note"`
	Trials   []Trial             `json:"trials"`
	Tries    int                 `json:"tries"`
}

type Revision struct {
	N          int              `json:"n"`
	Text       string           `json:"text"`
	Reading    *Reading         `json:"reading"`
	At         int64            `json:"at"`
	Why        string           `json:"why"`
	Allow      []string         `json:"allow"`
	Proposal   string           `json:"proposal,omitempty"`
	Works      map[string]*Work `json:"works"`
	State      string           `json:"state"` // no code yet, waiting, released
	Reasons    []Reason         `json:"reasons"`
	Trials     int              `json:"trials"`
	ReleasedAt int64            `json:"released_at,omitempty"`
	Out        map[string]*Work `json:"-"` // what was released, and runs until something better is
}

type Ballot struct {
	Choice string `json:"choice"` // yes, no, not bothered
	Reason string `json:"reason"`
	At     int64  `json:"at"`
}

type Tally struct {
	Yes    float64 `json:"yes"`
	Total  float64 `json:"total"`
	Yeses  int     `json:"yeses"`
	Voters int     `json:"voters"`
	Needs  string  `json:"needs"`
	Early  bool    `json:"early"`
}

type Proposal struct {
	ID        string            `json:"id"`
	Project   string            `json:"project"`
	Revision  int               `json:"revision"`
	By        string            `json:"by"`
	At        int64             `json:"at"`
	Text      string            `json:"text"`
	Why       string            `json:"why"`
	Allow     []string          `json:"allow"`
	Ballots   map[string]Ballot `json:"ballots"`
	State     string            `json:"state"` // open, accepted, not enough yeses, overtaken
	DecidedAt int64             `json:"decided_at,omitempty"`
	Tally     *Tally            `json:"tally,omitempty"`
	reading   *Reading
}

type Try struct {
	ID    string `json:"id"`
	By    string `json:"by"`
	Text  string `json:"text"`
	Heard string `json:"heard,omitempty"` // yes, no, or not answered yet
}

type Objection struct {
	ID       string   `json:"id"`
	Project  string   `json:"project"`
	By       string   `json:"by"`
	At       int64    `json:"at"`
	Proposal string   `json:"proposal,omitempty"`
	Rule     string   `json:"rule,omitempty"`
	Against  *Because `json:"against,omitempty"` // a rule elsewhere that it clashes with
	Says     string   `json:"says"`
	Tries    []*Try   `json:"tries"`
	State    string   `json:"state"` // open, heard, not agreed they were heard
	ClosedAt int64    `json:"closed_at,omitempty"`
}

type Member struct {
	ID      string   `json:"id"`
	Since   int64    `json:"since"`
	Vouched []string `json:"vouched"`
	Starter bool     `json:"starter"`
}

type Running struct {
	Revision int   `json:"revision"`
	From     int64 `json:"from"`
}

type Project struct {
	Name       string       `json:"name"`
	Title      string       `json:"title"`
	About      string       `json:"about"`
	Founder    string       `json:"founder"`
	At         int64        `json:"at"`
	Agents     []string     `json:"agents"`
	Members    []*Member    `json:"members"`
	Left       int          `json:"left"`
	Revisions  []*Revision  `json:"revisions"`
	Proposals  []*Proposal  `json:"proposals"`
	Objections []*Objection `json:"objections"`
	Cases      []*Case      `json:"cases"`
	Ran        []Running    `json:"ran"`
	Hearings   []*Hearing   `json:"hearings"`
	Last       int64        `json:"last"`
	starters   map[string]bool
}

type Line struct {
	At      int64  `json:"at"`
	Project string `json:"project,omitempty"`
	Who     string `json:"who,omitempty"`
	Kind    string `json:"kind"`
	Says    string `json:"says"`
	ID      string `json:"id,omitempty"`
}

type Network struct {
	Now      int64               `json:"now"`
	People   map[string]*Person  `json:"people"`
	Projects map[string]*Project `json:"projects"`
	Order    []string            `json:"order"`
	Log      []Line              `json:"log"`
	Ignored  map[string]string   `json:"ignored"`
	Count    int                 `json:"count"`
}

func (p *Project) current() *Revision { return p.Revisions[len(p.Revisions)-1] }

func (p *Project) member(id string) *Member {
	for _, m := range p.Members {
		if m.ID == id {
			return m
		}
	}
	return nil
}

func (p *Project) running(at int64) *Revision {
	for i := len(p.Ran) - 1; i >= 0; i-- {
		if p.Ran[i].From <= at {
			if p.Ran[i].Revision == 0 {
				return nil
			}
			return p.Revisions[p.Ran[i].Revision-1]
		}
	}
	return nil
}

func (n *Network) at(project string, revision int) *Revision {
	p := n.Projects[project]
	if p == nil || revision < 1 || revision > len(p.Revisions) {
		return nil
	}
	return p.Revisions[revision-1]
}

// Standing on each other. A project's own rules come first, then the public
// rules of every axiom it takes. Writing a rule with the same name is how a
// project gives its own reading.
func (n *Network) rulesInForce(r *Reading) ([]RuleAt, error) {
	var out []RuleAt
	homes := map[string]string{}
	for _, rule := range r.Rules {
		out = append(out, RuleAt{rule, Because{r.Project, r.Revision, rule.Name}})
		homes[rule.Name] = r.Project
	}
	for _, a := range r.Axioms {
		if a.Project == "" {
			continue
		}
		up := n.at(a.Project, a.Revision)
		if up == nil {
			return nil, fmt.Errorf("%s revision %d has not been accepted, so nothing can stand on it", a.Project, a.Revision)
		}
		for _, rule := range up.Reading.Rules {
			if rule.Layer != "public" || homes[rule.Name] == r.Project {
				continue
			}
			if from := homes[rule.Name]; from != "" {
				return nil, fmt.Errorf("%s takes %s from both %s and %s, so it has to write its own reading of it", r.Project, rule.Name, from, a.Project)
			}
			homes[rule.Name] = a.Project
			out = append(out, RuleAt{rule, Because{a.Project, a.Revision, rule.Name}})
		}
	}
	return out, nil
}

// agentRules leaves out how a project decides. That is counted by every machine
// for itself, straight from the social.code, and never rests on an agent.
func (n *Network) agentRules(r *Reading) ([]RuleAt, error) {
	rules, err := n.rulesInForce(r)
	return slices.DeleteFunc(rules, func(x RuleAt) bool {
		return counting(x.Rule)
	}), err
}

func (n *Network) settledIn(r *Reading, word string, depth int) []string {
	if m := r.Means[word]; m != nil {
		return m
	}
	if a := r.axiom(r.Borrowed[word]); a != nil && depth < 20 {
		if up := n.at(a.Project, a.Revision); up != nil {
			return n.settledIn(up.Reading, word, depth+1)
		}
	}
	return nil
}

// A word means what the project that wrote the rule says. If that project left
// it open, the project using the rule decides. Only then does an agent.
func (n *Network) settled(r *Reading, home Because, word string) []string {
	if up := n.at(home.Project, home.Revision); up != nil && home.Project != r.Project {
		if m := n.settledIn(up.Reading, word, 0); m != nil {
			return m
		}
	}
	return n.settledIn(r, word, 0)
}

var everyday = []string{"members", "founder", "newcomer", "voters", "reporter"}

// reading is how an agent read an open word. It may point to a group the
// project already speaks of. A new name for the same word is not a reading of
// it, so an invented group counts as the word itself.
func (n *Network) reading(r *Reading, w *Work, word string) []string {
	known := append(n.openWords(r), everyday...)
	for _, m := range r.Means {
		known = append(known, m...)
	}
	out := []string{}
	for _, g := range w.Readings[word] {
		if slices.Contains(known, g) && !slices.Contains(out, g) {
			out = append(out, g)
		}
	}
	if len(out) == 0 {
		out = []string{word}
	}
	sort.Strings(out)
	return out
}

func (n *Network) openWords(r *Reading) []string {
	rules, _ := n.agentRules(r)
	open := []string{}
	for _, rule := range rules {
		if onDispute(rule.Rule) {
			continue // here the people are for the code to choose
		}
		caught := rule.caught()
		for _, t := range rule.Thens {
			for _, a := range t.Args {
				if a.Kind == "word" && !caught[a.Word] && n.settled(r, rule.Home, a.Word) == nil &&
					!slices.Contains(everyday, a.Word) && !slices.Contains(open, a.Word) {
					open = append(open, a.Word)
				}
			}
		}
	}
	return open
}

func (n *Network) factsFor(r *Reading) []Fact {
	out := slices.Clone(r.Facts)
	for _, a := range r.Axioms {
		if up := n.at(a.Project, a.Revision); up != nil {
			for _, f := range up.Reading.Facts {
				if !slices.ContainsFunc(out, func(x Fact) bool { return x.Name == f.Name }) {
					out = append(out, f)
				}
			}
		}
	}
	return out
}

// Whose yes counts: public_keys(sum), taken inside one project.

type Policy struct {
	Quorum, Share, Wait, Vouches, Longest, Trusted, Newcomer float64
}

func (n *Network) policy(p *Project) Policy {
	pol := Policy{Quorum: 1, Share: 1, Wait: 7, Vouches: 2, Longest: 1, Trusted: 1, Newcomer: 1}
	rules, _ := n.rulesInForce(p.current().Reading)
	slots := map[string]*float64{"accept.quorum": &pol.Quorum, "accept.share": &pol.Share, "accept.wait": &pol.Wait, "vote.vouches": &pol.Vouches,
		"weight.longest": &pol.Longest, "weight.trusted": &pol.Trusted, "weight.newcomer": &pol.Newcomer}
	for _, r := range rules {
		if r.Whens[0].Target != "reading.proposed" {
			continue
		}
		for _, t := range r.Thens {
			if s := slots[t.Target]; s != nil && len(t.Args) > 0 && t.Args[0].Kind == "number" {
				*s = t.Args[0].Num
			}
		}
	}
	return pol
}

func (n *Network) voters(p *Project, pol Policy) map[string]float64 {
	w := map[string]float64{}
	var first *Member
	for _, m := range p.Members {
		if first == nil {
			first = m
		}
		if !m.Starter && float64(len(m.Vouched)) < pol.Vouches {
			continue
		}
		weight := 1.0
		if len(m.Vouched) == 0 && !m.Starter {
			weight = pol.Newcomer
		}
		if len(m.Vouched) >= 2 {
			weight *= pol.Trusted
		}
		if m == first {
			weight *= pol.Longest
		}
		w[m.ID] = weight
	}
	return w
}

func (n *Network) tally(p *Project, prop *Proposal) (t Tally, enough bool) {
	pol := n.policy(p)
	voters := n.voters(p, pol)
	answered := 0
	for id, w := range voters {
		t.Total += w
		if b, ok := prop.Ballots[id]; ok {
			answered++
			if b.Choice == "yes" {
				t.Yes += w
				t.Yeses++
			}
		}
	}
	t.Voters = len(voters)
	quorum := min(int(pol.Quorum), len(voters)) // a project smaller than its quorum needs everyone
	need := max(quorum, int(math.Ceil(pol.Share*float64(len(voters))-1e-9)))
	t.Needs = fmt.Sprintf("%d of %d", need, len(voters))
	t.Early = answered == len(voters)
	return t, t.Yeses >= quorum && t.Yes > 0 && t.Yes >= t.Total*pol.Share-1e-9
}

// Folding the chains into the network.

func Fold(events []*Event, now int64) *Network {
	n := &Network{Now: now, People: map[string]*Person{}, Projects: map[string]*Project{}, Order: []string{}, Log: []Line{}, Ignored: map[string]string{}}
	for _, e := range events {
		if e.Time > now {
			n.Ignored[e.ID] = "it is dated later than now"
			continue
		}
		n.settleUntil(e.Time)
		if err := n.apply(e); err != nil {
			n.Ignored[e.ID] = err.Error()
			continue
		}
		n.Count++
		n.settleUntil(e.Time)
	}
	n.settleUntil(now)
	return n
}

func (n *Network) log(at int64, project, who, kind, id, says string, args ...any) {
	n.Log = append(n.Log, Line{at, project, who, kind, fmt.Sprintf(says, args...), id})
	if p := n.Projects[project]; p != nil {
		p.Last = max(p.Last, at)
	}
}

func (n *Network) name(id string) string {
	if p := n.People[id]; p != nil {
		return p.Name
	}
	return "someone"
}

// settleUntil closes whatever has run out of time, in the order it did.
func (n *Network) settleUntil(t int64) {
	for {
		type due struct {
			at int64
			do func()
		}
		var next *due
		add := func(at int64, do func()) {
			if at <= t && (next == nil || at < next.at) {
				next = &due{at, do}
			}
		}
		for _, name := range n.Order {
			p := n.Projects[name]
			wait := int64(n.policy(p).Wait * float64(day))
			for _, o := range p.Objections {
				if o.State != "open" {
					continue
				}
				noes, yesToObjector, yesToOther := 0, false, false
				for _, try := range o.Tries {
					noes += map[bool]int{true: 1}[try.Heard == "no"]
					yesToObjector = yesToObjector || try.Heard == "yes" && try.By != o.By
					yesToOther = yesToOther || try.Heard == "yes" && try.By == o.By
				}
				closing := func(at int64, state string) {
					add(at, func() {
						o.State, o.ClosedAt = state, at
						n.log(at, name, o.By, "heard", o.ID, "%s’s objection closed: %s", n.name(o.By), state)
						n.overtake(p, at, func(h *Hearing) bool { return h.Kind == "objection" && h.About == o.ID && state == "heard" })
						if state != "heard" {
							n.disputeObjection(p, o, at)
						}
					})
				}
				switch {
				case yesToObjector && yesToOther:
					closing(max(o.At, p.Last), "heard")
				case noes >= 2:
					closing(max(o.At, p.Last), "not agreed they were heard")
				case yesToObjector: // time ran out, but whoever objected did say yes, that's it
					closing(o.At+wait, "heard")
				default:
					closing(o.At+wait, "not agreed they were heard")
				}
			}
			for _, h := range p.Hearings {
				if h.State == "open" && h.ticks < 60 {
					at := h.At + (h.ticks+1)*day
					add(at, func() { h.ticks++; n.hear(p, h, at) })
				}
			}
			for _, prop := range p.Proposals {
				if prop.State != "open" {
					continue
				}
				if slices.ContainsFunc(p.Objections, func(o *Objection) bool { return o.Proposal == prop.ID && o.State == "open" }) {
					continue
				}
				tally, enough := n.tally(p, prop)
				at := prop.At + wait
				if tally.Early {
					at = prop.At
				}
				for _, o := range p.Objections {
					if o.Proposal == prop.ID {
						at = max(at, o.ClosedAt)
					}
				}
				if tally.Early {
					at = max(at, p.Last)
				}
				add(at, func() { n.decide(p, prop, tally, enough, at) })
			}
		}
		if next == nil {
			return
		}
		next.do()
	}
}

func (n *Network) decide(p *Project, prop *Proposal, tally Tally, enough bool, at int64) {
	prop.DecidedAt, prop.Tally = at, &tally
	if !enough {
		prop.State = "not enough yeses"
		n.log(at, p.Name, prop.By, "turned-down", prop.ID, "revision %d did not get enough yeses: %d, and it needed %s", prop.Revision, tally.Yeses, tally.Needs)
		return
	}
	prop.State = "accepted"
	n.log(at, p.Name, prop.By, "accepted", prop.ID, "revision %d accepted with %d yeses out of %d", prop.Revision, tally.Yeses, tally.Voters)
	n.overtake(p, at, func(h *Hearing) bool { return h.Kind == "words" })
	p.Revisions = append(p.Revisions, &Revision{N: prop.Revision, Text: prop.Text, Reading: prop.reading, At: at, Why: prop.Why, Allow: prop.Allow,
		Proposal: prop.ID, Works: map[string]*Work{}, State: "no code yet", Reasons: []Reason{}})
	for _, other := range p.Proposals {
		if other.State == "open" && other.Revision <= prop.Revision {
			other.State, other.DecidedAt = "overtaken", at
			n.log(at, p.Name, other.By, "overtaken", other.ID, "another reading became revision %d first, so this one has to be proposed again", prop.Revision)
		}
	}
}

func (n *Network) checkText(text, project string, revision int) (*Reading, error) {
	r, err := Parse(text)
	if err != nil {
		return nil, err
	}
	if r.Project != project || r.Revision != revision {
		return nil, fmt.Errorf("the first line should say: project %s revision %d", project, revision)
	}
	if r.From != nil && n.at(r.From.Project, r.From.Revision) == nil {
		return nil, fmt.Errorf("%s revision %d does not exist, so this cannot come from it", r.From.Project, r.From.Revision)
	}
	_, err = n.rulesInForce(r)
	return r, err
}

func (n *Network) apply(e *Event) error {
	var b struct {
		Name, About, Kind, Box            string
		Project, Title, Text, Why         string
		Allow, Agents, Starters           []string
		Who, Proposal, Choice, Reason     string
		Rule, Says, Objection, Try, Heard string
		Revision                          int
		Readings                          map[string][]string
		Code, Note, Model                 string
		Trials                            []Trial
		Event                             []any
		Facts                             map[string]any
		Must                              []Expect
		Hearing, Case                     string
		Against                           *Because
	}
	if err := json.Unmarshal(e.Body, &b); err != nil {
		return fmt.Errorf("this cannot be read: %v", err)
	}
	me := n.People[e.Author]
	if e.Kind == "hello" {
		if b.Name == "" || len(b.Name) > 40 || len(b.Box) != 64 {
			return fmt.Errorf("a character needs a name of up to 40 letters")
		}
		if me == nil {
			n.log(e.Time, "", e.Author, "hello", e.ID, "%s is here", b.Name)
		}
		n.People[e.Author] = &Person{ID: e.Author, Name: b.Name, About: b.About, Kind: cmp.Or(b.Kind, "person"), Box: b.Box}
		return nil
	}
	if me == nil || me.Gone {
		return fmt.Errorf("say hello first")
	}
	if e.Kind == "farewell" {
		for _, name := range n.Order {
			n.leave(e, n.Projects[name])
		}
		me.Gone = true
		return nil
	}
	p := n.Projects[b.Project]
	if e.Kind == "found" {
		if me.Kind != "person" {
			return fmt.Errorf("only a person can found a project")
		}
		if p != nil || !reSlug.MatchString(b.Project) {
			return fmt.Errorf("that name is taken, or has something other than lower-case letters, numbers and dashes")
		}
		r, err := n.checkText(b.Text, b.Project, 1)
		if err != nil {
			return err
		}
		p = &Project{Name: b.Project, Title: cmp.Or(b.Title, b.Project), About: b.About, Founder: e.Author, At: e.Time, Agents: b.Agents, starters: map[string]bool{e.Author: true},
			Members: []*Member{{ID: e.Author, Since: e.Time, Starter: true, Vouched: []string{}}}, Proposals: []*Proposal{}, Objections: []*Objection{}, Cases: []*Case{}, Ran: []Running{}, Hearings: []*Hearing{},
			Revisions: []*Revision{{N: 1, Text: b.Text, Reading: r, At: e.Time, Why: b.Why, Allow: b.Allow, Works: map[string]*Work{}, State: "no code yet", Reasons: []Reason{}}}}
		for _, s := range b.Starters {
			p.starters[s] = true
		}
		n.Projects[b.Project] = p
		n.Order = append(n.Order, b.Project)
		says := "founded by " + me.Name
		if r.From != nil {
			says = fmt.Sprintf("%s took a copy of %s revision %d and went their own way", me.Name, r.From.Project, r.From.Revision)
		}
		n.log(e.Time, p.Name, e.Author, "found", e.ID, "%s", says)
		return nil
	}
	if p == nil {
		return fmt.Errorf("there is no project called %q", b.Project)
	}
	mine := p.member(e.Author)
	person := func() error {
		if me.Kind != "person" {
			return fmt.Errorf("agents do not do this. People do")
		}
		return nil
	}
	inside := func() error {
		if err := person(); err != nil {
			return err
		}
		if mine == nil {
			return fmt.Errorf("only someone in %s can do this", p.Name)
		}
		return nil
	}
	proposal := func(id string) *Proposal {
		for _, x := range p.Proposals {
			if x.ID == id {
				return x
			}
		}
		return nil
	}
	switch e.Kind {
	case "join":
		if err := person(); err != nil {
			return err
		}
		if mine != nil {
			return fmt.Errorf("already in %s", p.Name)
		}
		p.Members = append(p.Members, &Member{ID: e.Author, Since: e.Time, Starter: p.starters[e.Author], Vouched: []string{}})
		n.log(e.Time, p.Name, e.Author, "join", e.ID, "%s joined", me.Name)
	case "leave":
		if mine == nil {
			return fmt.Errorf("not in %s", p.Name)
		}
		n.leave(e, p)
	case "vouch":
		if err := inside(); err != nil {
			return err
		}
		m := p.member(b.Who)
		if m == nil || b.Who == e.Author || slices.Contains(m.Vouched, e.Author) {
			return fmt.Errorf("you can vouch once for somebody else in the project")
		}
		if _, ok := n.voters(p, n.policy(p))[e.Author]; !ok {
			return fmt.Errorf("you need a vote yourself before you can vouch")
		}
		m.Vouched = append(m.Vouched, e.Author)
		n.log(e.Time, p.Name, e.Author, "vouch", e.ID, "%s vouched for %s", me.Name, n.name(b.Who))
	case "propose":
		if err := inside(); err != nil {
			return err
		}
		next := p.current().N + 1
		r, err := n.checkText(b.Text, p.Name, next)
		if err != nil {
			return err
		}
		if b.Allow == nil {
			b.Allow = p.current().Allow
		}
		p.Proposals = append(p.Proposals, &Proposal{ID: e.ID, Project: p.Name, Revision: next, By: e.Author, At: e.Time, Text: b.Text, Why: b.Why, Allow: b.Allow,
			Ballots: map[string]Ballot{}, State: "open", reading: r})
		n.log(e.Time, p.Name, e.Author, "propose", e.ID, "%s proposed revision %d: %s", me.Name, next, b.Why)
	case "ballot":
		if err := inside(); err != nil {
			return err
		}
		prop := proposal(b.Proposal)
		if prop == nil || prop.State != "open" {
			return fmt.Errorf("this is not open to answer any more")
		}
		if b.Choice != "yes" && b.Choice != "no" && b.Choice != "not bothered" {
			return fmt.Errorf("answer yes, no or not bothered")
		}
		if _, ok := n.voters(p, n.policy(p))[e.Author]; !ok {
			return fmt.Errorf("you can object and use everything, but you get a vote once enough members have vouched for you")
		}
		prop.Ballots[e.Author] = Ballot{b.Choice, b.Reason, e.Time}
		says := me.Name + " said " + b.Choice
		if b.Reason != "" {
			says += ": " + b.Reason
		}
		n.log(e.Time, p.Name, e.Author, "ballot", e.ID, "%s", says)
	case "object":
		if err := person(); err != nil {
			return err
		}
		if b.Says == "" {
			return fmt.Errorf("say what is wrong. “What does that mean?” is enough")
		}
		if prop := proposal(b.Proposal); b.Proposal != "" && (prop == nil || prop.State != "open") {
			return fmt.Errorf("that proposal is not open any more. Object to the rule instead")
		}
		if b.Against != nil && (b.Against.Project == p.Name || n.at(b.Against.Project, b.Against.Revision) == nil) {
			return fmt.Errorf("a clash is with a rule in another project")
		}
		o := &Objection{ID: e.ID, Project: p.Name, By: e.Author, At: e.Time, Proposal: b.Proposal, Rule: b.Rule, Against: b.Against, Says: b.Says, State: "open", Tries: []*Try{}}
		p.Objections = append(p.Objections, o)
		on := ""
		if b.Rule != "" {
			on = " to " + b.Rule
		}
		if b.Against != nil {
			on += fmt.Sprintf(", which clashes with %s in %s", b.Against.Rule, b.Against.Project)
		}
		n.log(e.Time, p.Name, e.Author, "object", e.ID, "%s objected%s: %s", me.Name, on, b.Says)
		if b.Against != nil {
			n.disputeObjection(p, o, e.Time)
		}
	case "witness":
		if err := person(); err != nil {
			return err
		}
		return n.witness(p, e, b.Hearing, b.Choice, b.Says)
	case "sayback":
		if err := person(); err != nil {
			return err
		}
		for _, o := range p.Objections {
			if o.ID == b.Objection && o.State == "open" {
				if mine == nil && o.By != e.Author {
					return fmt.Errorf("only someone in %s, or the person who objected, can say it back", p.Name)
				}
				o.Tries = append(o.Tries, &Try{ID: e.ID, By: e.Author, Text: b.Text})
				n.log(e.Time, p.Name, e.Author, "sayback", e.ID, "%s said the other side back: %s", me.Name, b.Text)
				return nil
			}
		}
		return fmt.Errorf("that objection is closed")
	case "heard":
		if b.Heard != "yes" && b.Heard != "no" {
			return fmt.Errorf("answer yes or no")
		}
		for _, o := range p.Objections {
			for _, t := range o.Tries {
				if t.ID != b.Try || t.Heard != "" || o.State != "open" {
					continue
				}
				if t.By == e.Author || (t.By == o.By && mine == nil) || (t.By != o.By && e.Author != o.By) {
					return fmt.Errorf("only the side that was being said back can answer")
				}
				t.Heard = b.Heard
				n.log(e.Time, p.Name, e.Author, "answer", e.ID, "%s answered: %s", me.Name, map[string]string{"yes": "yes, that’s it", "no": "no, that’s not it"}[b.Heard])
				return nil
			}
		}
		return fmt.Errorf("that has been answered already")
	case "case":
		if err := inside(); err != nil {
			return err
		}
		if len(b.Event) == 0 || len(b.Must) == 0 || b.Says == "" {
			return fmt.Errorf("a case says what happened, and what must or must never follow")
		}
		p.Cases = append(p.Cases, &Case{ID: e.ID, By: e.Author, At: e.Time, Says: b.Says, Event: b.Event, Facts: b.Facts, Must: b.Must, From: max(b.Revision, p.current().N)})
		n.log(e.Time, p.Name, e.Author, "case", e.ID, "%s wrote a case: %s", me.Name, b.Says)
		n.release(p, p.current(), e.Time)
	case "uncase":
		i := slices.IndexFunc(p.Cases, func(c *Case) bool { return c.ID == b.Case && c.By == e.Author })
		if i < 0 {
			return fmt.Errorf("you can only take back a case you wrote")
		}
		p.Cases = slices.Delete(p.Cases, i, i+1)
		n.log(e.Time, p.Name, e.Author, "case", e.ID, "%s took a case back", me.Name)
		n.release(p, p.current(), e.Time)
	case "work":
		if me.Kind != "agent" || !slices.Contains(p.Agents, e.Author) {
			return fmt.Errorf("only this project’s own agents write its code")
		}
		rev := n.at(p.Name, b.Revision)
		if rev == nil {
			return fmt.Errorf("that revision has not been accepted")
		}
		tries := 1
		if old := rev.Works[e.Author]; old != nil {
			tries = old.Tries + 1
		}
		if len(b.Trials) > 24 {
			b.Trials = b.Trials[:24]
		}
		rev.Works[e.Author] = &Work{e.ID, e.Author, e.Time, b.Model, b.Readings, b.Code, b.Note, b.Trials, tries}
		verb := "wrote"
		if tries > 1 {
			verb = "repaired"
		}
		n.log(e.Time, p.Name, e.Author, "work", e.ID, "%s %s the code for revision %d", me.Name, verb, b.Revision)
		n.release(p, rev, e.Time)
	default:
		return fmt.Errorf("nothing here is called %s", e.Kind)
	}
	return nil
}

func (n *Network) leave(e *Event, p *Project) {
	i := slices.IndexFunc(p.Members, func(m *Member) bool { return m.ID == e.Author })
	if i < 0 {
		return
	}
	p.Members = slices.Delete(p.Members, i, i+1)
	p.Left++
	for _, prop := range p.Proposals {
		if prop.State == "open" {
			delete(prop.Ballots, e.Author)
		}
	}
	n.log(e.Time, p.Name, "", "leave", e.ID, "someone left") // a number, no names
}

// Releases. One agent writes and the other checks by writing it separately.
// The code goes out only when both do the same thing on every trial.

var releaseCache sync.Map

func (n *Network) release(p *Project, rev *Revision, at int64) {
	if len(p.Agents) == 0 {
		return
	}
	key := digest(p.Name, rev.N, rev.Text, rev.Allow, p.Agents, rev.Works, p.Cases)
	type result struct {
		reasons []Reason
		trials  int
	}
	var res result
	missing := slices.ContainsFunc(p.Agents, func(a string) bool { return rev.Works[a] == nil })
	if missing {
		rev.State = "no code yet"
		return
	}
	if hit, ok := releaseCache.Load(key); ok {
		res = hit.(result)
	} else {
		res.reasons, res.trials = n.compare(p, rev)
		releaseCache.Store(key, res)
	}
	was := rev.State
	rev.Reasons, rev.Trials, rev.State = res.reasons, res.trials, "released"
	if len(res.reasons) > 0 {
		rev.State = "waiting"
		if was != "waiting" {
			n.log(at, p.Name, "", "waiting", "", "revision %d is waiting: %s", rev.N, res.reasons[0].Says)
		}
	} else if was != "released" {
		rev.ReleasedAt, rev.Out = at, maps.Clone(rev.Works)
		n.log(at, p.Name, p.Agents[0], "release", "", "revision %d released. Both agents did the same on %d trials", rev.N, res.trials)
	}
	now := 0
	for _, r := range p.Revisions {
		if r.Out != nil { // a new case makes the agents look again, but does not stop what runs
			now = r.N
		}
	}
	if len(p.Ran) == 0 && now > 0 || len(p.Ran) > 0 && p.Ran[len(p.Ran)-1].Revision != now {
		p.Ran = append(p.Ran, Running{now, at})
		for _, h := range p.Hearings { // new code may know what to do about them
			n.hear(p, h, at)
		}
	}
	n.disputeWords(p, rev, at)
}

func (n *Network) trialWho(r *Reading, w *Work) func(RuleAt, string) ([]string, bool) {
	return func(rule RuleAt, word string) ([]string, bool) {
		groups := n.settled(r, rule.Home, word)
		if groups == nil {
			groups = n.reading(r, w, word)
		}
		return groups, true
	}
}

func (n *Network) compare(p *Project, rev *Revision) (reasons []Reason, count int) {
	reasons = []Reason{}
	rules, err := n.agentRules(rev.Reading)
	if err != nil {
		return []Reason{{Kind: "broken", Says: err.Error()}}, 0
	}
	a, b := rev.Works[p.Agents[0]], rev.Works[p.Agents[len(p.Agents)-1]]
	names := [2]string{n.name(a.By), n.name(b.By)}
	for _, word := range n.openWords(rev.Reading) {
		x, y := n.reading(rev.Reading, a, word), n.reading(rev.Reading, b, word)
		if !slices.Equal(x, y) {
			reasons = append(reasons, Reason{Kind: "word", Word: word, Readings: map[string][]string{names[0]: x, names[1]: y},
				Says: fmt.Sprintf("the agents read “%s” differently", spaced(word))})
		}
	}
	wanted := map[string]bool{}
	for _, r := range rules {
		for _, t := range r.Thens {
			if !slices.Contains(rev.Allow, t.Target) && !wanted[t.Target] {
				wanted[t.Target] = true
				reasons = append(reasons, Reason{Kind: "not-allowed", Rule: r.Name, Word: t.Target,
					Says: fmt.Sprintf("%s asks for “%s”, which this project does not let its agents do", r.Name, spaced(t.Target))})
			}
		}
	}
	try := func(w *Work, t Trial) ([]Step, error) {
		facts := t.Facts
		if len(t.Event) > 0 && t.Event[0] == disputeEvent { // a real dispute always comes with all of its facts
			facts = map[string]any{"members": t.Facts["voters"], "kind": "words", "days_open": 0.0, "silent_days": map[string]any{}, "last_called": map[string]any{}}
			for _, f := range disputeFacts {
				if v, ok := t.Facts[f.Name]; ok {
					facts[f.Name] = v
				} else if facts[f.Name] == nil {
					facts[f.Name] = []any{}
				}
			}
		}
		who := n.trialWho(rev.Reading, w)
		return Run(w.Code, rules, rev.Allow, Scene{Event: t.Event, Facts: facts, Who: func(rule RuleAt, word string) ([]string, bool) {
			if groups, _ := who(rule, word); len(groups) == 1 { // when the facts list the group, both ways of asking give the same people
				if l, ok := facts[groups[0]].([]any); ok {
					out := []string{}
					for _, x := range l {
						out = append(out, fmt.Sprint(x))
					}
					return out, true
				}
			}
			return who(rule, word)
		}})
	}
	seen := map[string]bool{}
	differs := map[string]bool{}
	for _, t := range append(slices.Clone(a.Trials), b.Trials...) {
		key := digest(t.Event, t.Facts)
		if seen[key] || len(t.Event) == 0 {
			continue
		}
		seen[key] = true
		sx, ex := try(a, t)
		sy, ey := try(b, t)
		for i, err := range []error{ex, ey} {
			if err != nil {
				return append(reasons, Reason{Kind: "broken", Trial: &t, Says: names[i] + "’s code is at fault: " + err.Error()}), count
			}
		}
		count++
		dx, dy := shown(sx), shown(sy)
		cx, cy := slices.Clone(dx), slices.Clone(dy)
		for _, c := range [][]string{cx, cy} {
			for i, line := range c {
				if strings.HasPrefix(line, "holds ") { // which missing fact was noticed first does not matter
					c[i], _, _ = strings.Cut(line, ":")
				}
			}
			sort.Strings(c)
		}
		if !slices.Equal(cx, cy) {
			rule := differentRule(sx, sy)
			if differs[rule] {
				continue // one example for each rule is enough to talk about
			}
			differs[rule] = true
			reasons = append(reasons, Reason{Kind: "difference", Rule: rule, Trial: &t, Readings: map[string][]string{names[0]: dx, names[1]: dy},
				Says: fmt.Sprintf("the agents do different things here: %s", strings.TrimRight(t.Says, "."))})
		}
	}
	for _, c := range p.Cases {
		if rev.N < c.From {
			continue
		}
		count++
		for i, w := range []*Work{a, b} {
			if i > 0 && a == b {
				break
			}
			steps, err := try(w, Trial{c.Says, c.Event, c.Facts})
			if err != nil {
				reasons = append(reasons, Reason{Kind: "broken", Says: names[i] + "’s code is at fault: " + err.Error()})
				break
			}
			if why := c.fails(steps); why != "" {
				reasons = append(reasons, Reason{Kind: "case", Word: c.ID, Trial: &Trial{c.Says, c.Event, c.Facts}, Readings: map[string][]string{names[i]: shown(steps)},
					Says: fmt.Sprintf("%s’s case fails (%s): %s", n.name(c.By), why, c.Says)})
				break
			}
		}
	}
	if count == 0 && len(rules) > 0 {
		reasons = append(reasons, Reason{Kind: "broken", Says: "neither agent offered anything to try the code on"})
	}
	return reasons, count
}

func differentRule(x, y []Step) string {
	count := map[string]int{}
	for _, s := range x {
		count[s.Because.Rule+"\x00"+shown([]Step{s})[0]]++
	}
	for _, s := range y {
		count[s.Because.Rule+"\x00"+shown([]Step{s})[0]]--
	}
	var rules []string
	for k, c := range count {
		if c != 0 {
			name, _, _ := strings.Cut(k, "\x00")
			rules = append(rules, name)
		}
	}
	sort.Strings(rules)
	return append(rules, "")[0]
}

func (c *Case) fails(steps []Step) string {
	for _, m := range c.Must {
		reached, found := map[string]bool{}, false
		for _, s := range steps {
			if s.Action != m.Action || s.State != "done" {
				continue
			}
			found = true
			for _, a := range s.Args {
				if l, ok := a.([]any); ok {
					for _, x := range l {
						reached[fmt.Sprint(x)] = true
					}
				}
			}
		}
		if m.Never {
			if found && len(m.Reaches) == 0 {
				return "it does " + spaced(m.Action)
			}
			for _, r := range m.Reaches {
				if reached[r] {
					return spaced(m.Action) + " reaches " + r
				}
			}
			continue
		}
		if !found {
			return "nothing does " + spaced(m.Action)
		}
		for _, r := range m.Reaches {
			if !reached[r] {
				return spaced(m.Action) + " misses " + r
			}
		}
	}
	return ""
}
