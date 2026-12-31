package main

// The system asks, the person answers or doesn't. Everything a person might be
// asked comes through one queue, one question at a time, worded so it can be
// read on a screen, spoken by a voice, or shown on something with two buttons:
//
//	a value       to find out what you hold to be true, which can become an axiom
//	a clash       two of your projects mean different things by the same word
//	a witness     a project's social.code has called you to hear a dispute
//	being heard   somebody has said your side back to you
//	a decision    a revision is waiting for your yes, no or not bothered
//
// How a person may be asked is social.code too. Any project can say, and the
// gentlest of all the projects you are in is the one that counts:
//
//	when person.asked
//	then ask.quiet 22 8     never between these hours
//	then ask.most 3         questions a day
//	then ask.again 2        days before a skipped question comes back
//	then ask.skips 2        skips before it is never asked again

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

type Choice struct {
	Key  string `json:"key"`
	Says string `json:"says"`
}

type Ask struct {
	ID      string   `json:"id"`
	Kind    string   `json:"kind"`
	Says    string   `json:"says"`
	Title   string   `json:"title"`
	Choices []Choice `json:"choices"`
	Words   string   `json:"words"` // "", "can" or "must" be answered in the person's own words
	Try     []string `json:"try,omitempty"`
	Project string   `json:"project,omitempty"`
	Why     string   `json:"why"`
	By      *Because `json:"by,omitempty"`
	More    string   `json:"more,omitempty"` // said only if they ask, or can see it
	Private bool     `json:"private"`
	do      func(choice, says string) error
	pass    func() error
}

type Manners struct {
	Quiet  [2]int  `json:"quiet"`
	Most   int     `json:"most"`
	Again  float64 `json:"again"`
	Skips  int     `json:"skips"`
	By     string  `json:"by"`
	Hushed string  `json:"hushed,omitempty"` // why nothing is being asked now
}

func (n *Network) manners(id string) Manners {
	m := Manners{Quiet: [2]int{22, 8}, Most: 3, Again: 2, Skips: 2}
	quietest := -1.0
	var by []string
	most, again, skips := -1.0, -1.0, -1.0
	for _, name := range n.Order {
		p := n.Projects[name]
		if p.member(id) == nil {
			continue
		}
		used := false
		if q := n.setting(p, "ask.quiet"); len(q) > 1 {
			from, to := int(q[0])%24, int(q[1])%24
			if long := float64((to - from + 24) % 24); from >= 0 && to >= 0 && long > quietest {
				quietest, m.Quiet, used = long, [2]int{from, to}, true
			}
		}
		if v := n.setting(p, "ask.most"); len(v) > 0 && (most < 0 || v[0] < most) {
			most, used = max(v[0], 0), true
		}
		if v := n.setting(p, "ask.again"); len(v) > 0 && v[0] > again {
			again, used = v[0], true
		}
		if v := n.setting(p, "ask.skips"); len(v) > 0 && (skips < 0 || v[0] < skips) {
			skips, used = max(v[0], 0), true
		}
		if used {
			by = append(by, p.Title)
		}
	}
	if most >= 0 {
		m.Most = int(most)
	}
	if again >= 0 {
		m.Again = again
	}
	if skips >= 0 {
		m.Skips = int(skips)
	}
	m.By = strings.Join(by, " and ")
	return m
}

func (m Manners) quietAt(hour int) bool {
	from, to := m.Quiet[0], m.Quiet[1]
	if from <= to {
		return hour >= from && hour < to
	}
	return hour >= from || hour < to
}

func choices(says ...string) []Choice {
	out := []Choice{}
	for i, s := range says {
		out = append(out, Choice{strconv.Itoa(i + 1), s})
	}
	return out
}

// asks lists what this person could be asked now, most pressing first.
func (n *Node) asks(net *Network, c *Character, ledger []Entry, skipped bool) ([]*Ask, Manners) {
	id, now := c.ID(), n.now()
	m := net.manners(id)
	out := []*Ask{}
	public := func(kind string, body map[string]any) error {
		_, err := n.sign(c, kind, body)
		return err
	}
	keep := func(e Entry) error {
		es, err := c.Ledger()
		if err != nil {
			return err
		}
		e.At = time.UnixMilli(n.now()).UTC()
		return c.SaveLedger(append(es, e))
	}
	for _, name := range net.Order {
		p := net.Projects[name]
		for _, h := range p.Hearings {
			if h.seatOf(id) == nil || h.By == nil {
				continue
			}
			by := *h.By
			who := fmt.Sprintf("%s has a dispute, and you have been called as a witness.", p.Title)
			if len(h.Seats) > 1 {
				who = fmt.Sprintf("%s has a dispute, and you are the %s person called to hear it.", p.Title, ordinal(slices.IndexFunc(h.Seats, func(s *Seat) bool { return s.Who == id })+1))
			}
			out = append(out, &Ask{ID: "witness " + h.ID, Kind: "witness", Project: name, Title: "You have been called as a witness", Says: strings.TrimSpace(who + " " + h.Asks), More: "What is disputed: " + sentence(h.Says) + net.bothSides(p, h), Choices: choices(h.Options...), Words: "can", By: &by,
				Why: fmt.Sprintf("Nobody picked you. The agents of %s ran the rule “%s” from %s, on what everyone can see, and every machine got the same names. You can pass, and the rule decides what happens then.", h.RunBy, spaced(by.Rule), by.Project),
				do: func(choice, says string) error {
					return public("witness", map[string]any{"project": name, "hearing": h.ID, "choice": choice, "says": says})
				},
				pass: func() error {
					return public("witness", map[string]any{"project": name, "hearing": h.ID, "choice": "pass"})
				}})
		}
		for _, o := range p.Objections {
			for _, t := range o.Tries {
				if o.State != "open" || t.Heard != "" || t.By == id || (t.By == o.By && p.member(id) == nil) || (t.By != o.By && o.By != id) {
					continue
				}
				out = append(out, &Ask{ID: "heard " + t.ID, Kind: "heard", Project: name, Title: net.name(t.By) + " has said your side back", Choices: choices("yes, that’s it", "no, that’s not it"),
					Says: fmt.Sprintf("In %s, %s said the other side back like this: “%s” Is that what was meant?", p.Title, net.name(t.By), t.Text), Why: "An objection stays open until both sides agree they were heard, or time runs out.",
					do: func(choice, _ string) error {
						return public("heard", map[string]any{"project": name, "try": t.ID, "heard": choice[:strings.Index(choice, ",")]})
					}})
			}
		}
		if _, votes := net.voters(p, net.policy(p))[id]; votes {
			for _, prop := range p.Proposals {
				if _, done := prop.Ballots[id]; prop.State != "open" || done {
					continue
				}
				out = append(out, &Ask{ID: "decide " + prop.ID, Kind: "decide", Project: name, Title: fmt.Sprintf("%s wants to change %s", net.name(prop.By), p.Title), Choices: choices("yes", "no", "not bothered"), Words: "can",
					Says: fmt.Sprintf("%s wants to change %s: %s What do you say?", net.name(prop.By), p.Title, sentence(prop.Why)), More: net.changesAloud(p, prop), Why: "You have a vote in " + p.Title + ". Saying nothing does not count as a yes, so skipping this works like a quiet no.",
					do: func(choice, says string) error {
						return public("ballot", map[string]any{"project": name, "proposal": prop.ID, "choice": choice, "reason": says})
					}})
			}
		}
	}
	out = append(out, n.clashes(net, c, keep)...)
	// A value is drawn out in two steps: what you would do, then what that says you hold.
	latest := -1
	for i, e := range ledger {
		if e.Kind == "value" && e.Ask != "" && e.Text != "" && e.Text != "Skipped." {
			latest = i
		}
	}
	if latest >= 0 && ledger[latest].Hold == "" && now-ledger[latest].At.UnixMilli() < 3*day {
		e := ledger[latest]
		out = append(out, &Ask{ID: "hold " + digest(e.Ask)[:16], Kind: "value", Title: "What do you hold to be true?", Words: "must", Private: true, Says: fmt.Sprintf("You said: “%s” So what do you hold to be true? One sentence, the way you’d say it.", e.Text),
			Why: "A sentence you keep can become the axiom of a project. It stays on this machine until you publish it.",
			do: func(_, says string) error {
				es, err := c.Ledger()
				if err != nil {
					return err
				}
				for i := range es {
					if es[i].Kind == "value" && es[i].Ask == e.Ask && es[i].At.Equal(e.At) {
						es[i].Hold = says
					}
				}
				return c.SaveLedger(es)
			}})
	}
	// A skipped question counts as asked, so nextQuestion moves on by itself.
	q := net.nextQuestion(id, ledger)
	out = append(out, &Ask{ID: "value " + digest(q.Ask)[:16], Kind: "value", Title: "A question for you", Says: q.Ask, Words: "must", Try: q.Try, Private: true, Why: "It helps find out what you hold to be true. Your answer stays on this machine.",
		do:   func(_, says string) error { return keep(Entry{Kind: "value", Ask: q.Ask, Tag: q.Tag, Text: says}) },
		pass: func() error { return keep(Entry{Kind: "value", Ask: q.Ask, Tag: q.Tag, Text: "Skipped."}) }})

	// Somebody is waiting for a witness, then for an answer, then for a vote. You can wait for yourself.
	first := []string{"witness", "heard", "decide", "clash", "value"}
	slices.SortStableFunc(out, func(a, b *Ask) int { return slices.Index(first, a.Kind) - slices.Index(first, b.Kind) })

	// Skips are remembered here and nowhere else.
	answered, today := 0, time.UnixMilli(now).UTC().Format(time.DateOnly)
	skips, last := map[string]int{}, map[string]int64{}
	for _, e := range ledger {
		if e.Kind == "skipped" {
			skips[e.Tag]++
			last[e.Tag] = e.At.UnixMilli()
		}
		if (e.Kind == "answered" || e.Kind == "skipped") && !strings.HasPrefix(e.Tag, "hold ") && e.At.UTC().Format(time.DateOnly) == today {
			answered++
		}
	}
	out = slices.DeleteFunc(out, func(a *Ask) bool {
		return !skipped && skips[a.ID] > 0 && (skips[a.ID] >= m.Skips || now-last[a.ID] < int64(m.Again*float64(day)))
	})
	switch {
	case m.quietAt(time.UnixMilli(now).In(n.zone()).Hour()):
		m.Hushed = fmt.Sprintf("These are quiet hours, %d to %d.", m.Quiet[0], m.Quiet[1])
	case answered >= m.Most:
		m.Hushed = fmt.Sprintf("You have been asked %d things today, and that is the most.", answered)
	}
	for _, a := range out {
		if a.Choices == nil {
			a.Choices = []Choice{}
		}
	}
	return out, m
}

func ordinal(n int) string {
	if n < 6 {
		return []string{"", "first", "second", "third", "fourth", "fifth"}[n]
	}
	return "next"
}

func (n *Node) zone() *time.Location {
	if n.clock != "" {
		return time.UTC
	}
	return time.Local
}

func sentence(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "none was given."
	}
	if !strings.ContainsAny(s[len(s)-1:], ".!?") {
		s += "."
	}
	return s
}

// bothSides reads out the rule in dispute, and the one it is said to clash with.
func (n *Network) bothSides(p *Project, h *Hearing) string {
	out := ""
	read := func(q *Project, revision int, rule string) {
		if rev := n.at(q.Name, revision); rev != nil {
			for _, x := range n.aloud(rev.Reading, "") {
				if x.Name == rule {
					out += fmt.Sprintf(" In %s, “%s” says: %s", q.Title, spaced(rule), sentence(x.Says))
				}
			}
		}
	}
	read(p, p.current().N, h.Rule)
	for _, o := range p.Objections {
		if o.ID == h.About && o.Against != nil {
			read(n.Projects[o.Against.Project], o.Against.Revision, o.Against.Rule)
		}
	}
	return out
}

// changesAloud says what a proposal changes, rule by rule, for someone listening.
func (n *Network) changesAloud(p *Project, prop *Proposal) string {
	says := func(r *Reading) map[string]string {
		out := map[string]string{}
		for _, x := range n.aloud(r, "") {
			if x.Project == p.Name {
				out[x.Name] = x.Says
			}
		}
		return out
	}
	was, is := says(p.current().Reading), says(prop.reading)
	var out []string
	for _, x := range prop.reading.Rules {
		switch {
		case was[x.Name] == "":
			out = append(out, fmt.Sprintf("It adds “%s”. %s", spaced(x.Name), is[x.Name]))
		case was[x.Name] != is[x.Name]:
			out = append(out, fmt.Sprintf("It changes “%s” to: %s", spaced(x.Name), is[x.Name]))
		}
	}
	for _, x := range p.current().Reading.Rules {
		if is[x.Name] == "" {
			out = append(out, fmt.Sprintf("It takes away “%s”.", spaced(x.Name)))
		}
	}
	if len(out) == 0 {
		return "No rule is worded differently; the axioms or the meanings of words change."
	}
	return strings.Join(out, " ")
}

// clashes finds one word that two of your projects settle differently. Only you
// know you are bothered by it, so only you are asked.
func (n *Node) clashes(net *Network, c *Character, keep func(Entry) error) []*Ask {
	type place struct {
		p     *Project
		means []string
	}
	words, order := map[string][]place{}, []string{}
	for _, name := range net.Order {
		p := net.Projects[name]
		if p.member(c.ID()) == nil {
			continue
		}
		r := p.current().Reading
		var mine []string
		for w := range r.Means {
			mine = append(mine, w)
		}
		slices.Sort(mine)
		for _, w := range mine {
			if words[w] == nil {
				order = append(order, w)
			}
			words[w] = append(words[w], place{p, r.Means[w]})
		}
	}
	ledger, _ := c.Ledger()
	out := []*Ask{}
	for _, w := range order {
		for i, a := range words[w] {
			for _, b := range words[w][i+1:] {
				x, y := slices.Sorted(slices.Values(a.means)), slices.Sorted(slices.Values(b.means))
				id := "clash " + digest(w, a.p.Name, x, b.p.Name, y)[:16]
				if slices.Equal(x, y) || slices.ContainsFunc(ledger, func(e Entry) bool { return e.Tag == id && e.Kind == "clash" }) {
					continue
				}
				rule := func(p *Project) string {
					for _, r := range p.current().Reading.Rules {
						for _, t := range r.Thens {
							if slices.ContainsFunc(t.Args, func(a Arg) bool { return a.Word == w }) {
								return r.Name
							}
						}
					}
					return ""
				}
				ra, rb := rule(a.p), rule(b.p)
				if ra == "" || rb == "" {
					continue
				}
				say := func(m []string) string { return spaced(strings.Join(m, " and ")) }
				out = append(out, &Ask{ID: id, Kind: "clash", Title: fmt.Sprintf("Two of your projects read “%s” differently", spaced(w)), Project: a.p.Name, Words: "can", Choices: choices("both are fine", "they clash"),
					Says: fmt.Sprintf("In %s, “%s” means %s. In %s it means %s. You are in both. Are both fine, or do they clash?", a.p.Title, spaced(w), say(a.means), b.p.Title, say(b.means)),
					Why:  "“Both are fine” stays on this machine. “They clash” raises it in public, in " + a.p.Title + ", and witnesses are called if its social.code says so.",
					do: func(choice, says string) error {
						if choice == "they clash" {
							if says == "" {
								says = fmt.Sprintf("“%s” means %s here and %s in %s, and I am in both.", spaced(w), say(a.means), say(b.means), b.p.Title)
							}
							if _, err := n.sign(c, "object", map[string]any{"project": a.p.Name, "rule": ra, "says": says, "against": Because{b.p.Name, b.p.current().N, rb}}); err != nil {
								return err
							}
						}
						return keep(Entry{Kind: "clash", Tag: id, Text: choice})
					}})
			}
		}
	}
	return out
}

// reply answers a question, or skips it. A skip is kept in the private ledger.
// Only a witness's pass is public, because the rule has to know the chair is empty.
func (n *Node) replyTo(c *Character, id, choice, says string) error {
	ledger, err := c.Ledger()
	if err != nil {
		return err
	}
	asks, _ := n.asks(n.network(), c, ledger, true) // something skipped can still be answered
	i := slices.IndexFunc(asks, func(a *Ask) bool { return a.ID == id })
	if i < 0 {
		return errors.New("that question has gone")
	}
	a, kind := asks[i], "answered"
	says = strings.TrimSpace(says)
	if choice == "skip" {
		kind = "skipped"
		if a.pass != nil {
			err = a.pass()
		}
	} else {
		for _, x := range a.Choices {
			if x.Key == choice {
				choice = x.Says
			}
		}
		if len(a.Choices) > 0 && !slices.ContainsFunc(a.Choices, func(x Choice) bool { return x.Says == choice }) {
			return errors.New("pick one of the answers, or skip it")
		}
		if a.Words == "must" && says == "" {
			return errors.New("say it in your own words, or skip it")
		}
		err = a.do(choice, says)
	}
	if err != nil {
		return err
	}
	es, err := c.Ledger()
	if err != nil {
		return err
	}
	return c.SaveLedger(append(es, Entry{Kind: kind, At: time.UnixMilli(n.now()).UTC(), Tag: a.ID, Text: a.Title}))
}
