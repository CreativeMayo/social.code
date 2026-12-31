package main

// One person's machine. It holds their characters and its own copy of
// everything public, and swaps what is missing with any other machine it can
// reach. A server is the same swap with nobody living in it.

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Config struct {
	Server string   `json:"server"` // helps machines find each other and catch up
	Peers  []string `json:"peers"`  // machines to ask directly
}

type Node struct {
	home    string
	store   *Store
	clock   string // a file holding a number of milliseconds to add, for simulations
	addr    string // where other machines can reach this one, if they can
	mu      sync.Mutex
	config  Config
	chars   []*Character
	seen    map[string]int64 // addresses heard of, and when. Never written down.
	link    map[string]string
	net     *Network
	netAt   int
	netTime int64
	agentAt map[string]time.Time
	client  *http.Client
	unsaid  map[string][2]string // an answer heard but not yet signed, by question
}

func openNode(home string) (*Node, error) {
	store, err := openStore(filepath.Join(home, "copies"))
	if err != nil {
		return nil, err
	}
	n := &Node{home: home, store: store, seen: map[string]int64{}, link: map[string]string{}, agentAt: map[string]time.Time{}, unsaid: map[string][2]string{}, client: &http.Client{Timeout: 10 * time.Second}}
	if raw, err := os.ReadFile(filepath.Join(home, "config.json")); err == nil {
		json.Unmarshal(raw, &n.config)
	}
	keys, _ := filepath.Glob(filepath.Join(home, "characters", "*", "key.json"))
	for _, path := range keys {
		raw, err := os.ReadFile(path)
		c := &Character{dir: filepath.Dir(path)}
		if err != nil || json.Unmarshal(raw, c) != nil {
			return nil, fmt.Errorf("%s cannot be read", path)
		}
		c.open()
		n.chars = append(n.chars, c)
	}
	return n, nil
}

func (n *Node) now() int64 {
	t := time.Now().UnixMilli()
	if n.clock != "" {
		raw, _ := os.ReadFile(n.clock)
		add, _ := strconv.ParseInt(strings.TrimSpace(string(raw)), 10, 64)
		t += add
	}
	return t
}

func (n *Node) network() *Network {
	n.mu.Lock()
	defer n.mu.Unlock()
	now := n.now()
	if n.net == nil || n.netAt != n.store.Version() || now-n.netTime > 30_000 || now < n.netTime {
		n.netAt, n.netTime = n.store.Version(), now
		es := n.store.All()
		if len(es) > 0 { // clocks differ a little, and what has been let in should count at once
			now = max(now, es[len(es)-1].Time)
		}
		n.net = Fold(es, now)
	}
	return n.net
}

func (n *Node) as(who string) (*Character, error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	for _, c := range n.chars {
		if c.Kind == "person" && (who == "" || c.Name == who || c.ID() == who) {
			return c, nil
		}
	}
	return nil, fmt.Errorf("there is no character called %q on this machine", who)
}

func (n *Node) create(name, about, kind string) (*Character, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 40 {
		return nil, errors.New("a character needs a name of up to 40 letters")
	}
	c, err := newCharacter(filepath.Join(n.home, "characters", digest(name, time.Now().UnixNano())[:10]), name, kind)
	if err != nil {
		return nil, err
	}
	n.mu.Lock()
	n.chars = append(n.chars, c)
	n.mu.Unlock()
	_, err = n.sign(c, "hello", map[string]any{"name": name, "about": about, "kind": kind, "box": c.Box()})
	return c, err
}

// sign tries a statement on a copy of the network first, so nobody signs
// something the network would ignore.
func (n *Node) sign(c *Character, kind string, body map[string]any) (*Event, error) {
	now := n.now()
	es := n.store.All()
	at := now
	if len(es) > 0 {
		at = max(at, es[len(es)-1].Time+1)
	}
	try := &Event{Author: c.ID(), Seq: 1 << 30, Time: at, Kind: kind, Body: must(json.Marshal(body)), ID: "try"}
	if why := Fold(append(es, try), at).Ignored["try"]; why != "" {
		return nil, errors.New(why)
	}
	return n.store.Sign(c, now, kind, body)
}

// Swapping copies.

type Swap struct {
	Have     map[string]int `json:"have,omitempty"`
	Letters  []string       `json:"letters,omitempty"`
	Events   []*Event       `json:"events,omitempty"`
	Sealed   []*Letter      `json:"sealed,omitempty"`
	Address  string         `json:"address,omitempty"`
	Machines []string       `json:"machines,omitempty"`
	Now      int64          `json:"now,omitempty"`
}

const addressLife = 10 * 60 * 1000 // ten minutes. The friends said never longer than a day.

func (n *Node) letterIDs() []string {
	ids := []string{}
	for _, l := range n.store.Letters() {
		ids = append(ids, l.ID)
	}
	return ids
}

func (n *Node) take(s Swap) {
	limit := n.now() + 10*60*1000
	stop := map[string]bool{}
	s.Events = slices.DeleteFunc(s.Events, func(e *Event) bool {
		stop[e.Author] = stop[e.Author] || e.Time > limit // from a clock that is wrong, or lying
		return stop[e.Author]
	})
	n.store.Add(s.Events...)
	n.store.AddLetters(n.now(), s.Sealed...)
}

func (n *Node) serveSwap(w http.ResponseWriter, r *http.Request) {
	var in Swap
	if r.Method != "POST" || json.NewDecoder(io.LimitReader(r.Body, 64<<20)).Decode(&in) != nil {
		http.Error(w, "send a swap", 400)
		return
	}
	n.take(in)
	n.store.Bin(n.now())
	out := Swap{Have: n.store.Have(), Letters: n.letterIDs(), Now: n.now()}
	if in.Have != nil {
		out.Events, out.Sealed = n.store.Missing(in.Have, in.Letters)
	}
	out.Machines = n.machines(in.Address)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}

func (n *Node) machines(add ...string) []string {
	n.mu.Lock()
	defer n.mu.Unlock()
	now := time.Now().UnixMilli()
	for _, a := range add {
		if strings.HasPrefix(a, "http://") || strings.HasPrefix(a, "https://") {
			if len(n.seen) < 1000 && len(a) < 200 {
				n.seen[a] = now
			}
		}
	}
	maps.DeleteFunc(n.seen, func(_ string, t int64) bool { return now-t > addressLife })
	return slices.Sorted(maps.Keys(n.seen))
}

func (n *Node) swap(addr string) (int, error) {
	post := func(s Swap) (*Swap, error) {
		s.Address = n.addr
		resp, err := n.client.Post(strings.TrimRight(addr, "/")+"/swap", "application/json", bytes.NewReader(must(json.Marshal(s))))
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			return nil, errors.New(resp.Status)
		}
		var out Swap
		return &out, json.NewDecoder(io.LimitReader(resp.Body, 256<<20)).Decode(&out)
	}
	theirs, err := post(Swap{Have: n.store.Have(), Letters: n.letterIDs()})
	if err != nil {
		return 0, err
	}
	n.take(*theirs)
	es, ls := n.store.Missing(theirs.Have, theirs.Letters)
	if len(es)+len(ls) > 0 {
		if _, err := post(Swap{Events: es, Sealed: ls}); err != nil {
			return 0, err
		}
	}
	return len(theirs.Events) + len(theirs.Sealed), nil
}

// round swaps with the server and with a few machines directly. If the server
// is gone, the machines carry on between themselves.
func (n *Node) round() {
	n.store.Bin(n.now())
	n.mu.Lock()
	config := n.config
	n.mu.Unlock()
	ask := slices.Clone(config.Peers)
	if config.Server != "" {
		ask = append(ask, config.Server)
	}
	for _, a := range n.machines() {
		if a != n.addr && !slices.Contains(ask, a) {
			ask = append(ask, a)
		}
	}
	var wg sync.WaitGroup
	for _, a := range ask {
		wg.Add(1)
		go func() {
			defer wg.Done()
			state := "connected"
			if _, err := n.swap(a); err != nil {
				state = "out of reach"
			}
			n.mu.Lock()
			n.link[a] = state
			n.mu.Unlock()
		}()
	}
	wg.Wait()
	// A machine learns of the others from the server, and then asks them itself.
	if config.Server != "" && n.addr != "" {
		if resp, err := n.client.Post(strings.TrimRight(config.Server, "/")+"/swap", "application/json", bytes.NewReader(must(json.Marshal(Swap{Address: n.addr})))); err == nil {
			var out Swap
			json.NewDecoder(resp.Body).Decode(&out)
			resp.Body.Close()
			for _, a := range out.Machines {
				if a != n.addr {
					n.machines(a)
				}
			}
		}
	}
}

func (n *Node) keepSwapping(every time.Duration) {
	for {
		n.round()
		time.Sleep(every)
	}
}

// The agents on this machine. A person who founds a project here gets two.

func (n *Node) agents() map[string]bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	mine := map[string]bool{}
	for _, c := range n.chars {
		if c.Kind == "agent" {
			mine[c.ID()] = true
		}
	}
	return mine
}

var agentNames = []string{"Heron", "Linnet", "Marten", "Plover", "Sorrel", "Teasel", "Bracken", "Dunnock", "Fennel", "Siskin", "Yarrow", "Vole", "Whinchat", "Alder", "Sedge", "Pipit"}

func (n *Node) newAgents() ([]string, error) {
	taken := map[string]bool{}
	for _, p := range n.network().People {
		taken[p.Name] = true
	}
	var ids []string
	for i := 0; len(ids) < 2; i++ {
		name := agentNames[i%len(agentNames)]
		if i >= len(agentNames) {
			name += " " + strconv.Itoa(i/len(agentNames)+1)
		}
		if taken[name] {
			continue
		}
		c, err := n.create(name, "Writes code from social.code.", "agent")
		if err != nil {
			return nil, err
		}
		ids = append(ids, c.ID())
	}
	return ids, nil
}

func (n *Node) publishWork(agent string, body map[string]any) error {
	n.mu.Lock()
	i := slices.IndexFunc(n.chars, func(c *Character) bool { return c.ID() == agent })
	n.mu.Unlock()
	if i < 0 {
		return errors.New("that agent does not live on this machine")
	}
	_, err := n.sign(n.chars[i], "work", body)
	return err
}

func (n *Node) runAgents(ctx context.Context) {
	for {
		net := n.network()
		for _, j := range net.jobs(n.agents()) {
			key := j.Agent + j.Project + strconv.Itoa(j.Revision) + j.Why
			if time.Since(n.agentAt[key]) < time.Minute {
				continue
			}
			n.agentAt[key] = time.Now()
			p := net.Projects[j.Project]
			body := net.standIn(p, p.current())
			if hasModel() {
				var err error
				if body, err = askHaiku(ctx, j); err != nil {
					fmt.Fprintln(os.Stderr, "agent:", err)
					continue
				}
			}
			if err := n.publishWork(j.Agent, body); err != nil {
				fmt.Fprintln(os.Stderr, "agent:", err)
			}
		}
		time.Sleep(time.Second)
	}
}

// Letters between the people in a plan.

type Report struct {
	Type     string              `json:"type"` // report or answer
	Project  string              `json:"project"`
	Revision int                 `json:"revision"`
	Event    []any               `json:"event,omitempty"`
	Facts    map[string]any      `json:"facts,omitempty"`
	Circles  map[string][]string `json:"circles,omitempty"`
	Says     string              `json:"says,omitempty"`
	About    string              `json:"about,omitempty"` // the report an answer belongs to
	Choice   string              `json:"choice,omitempty"`
}

type Happening struct {
	ID      string   `json:"id"`
	From    string   `json:"from"`
	At      int64    `json:"at"`
	Expires int64    `json:"expires"`
	Report  Report   `json:"report"`
	Steps   []Step   `json:"steps"`
	ForMe   []int    `json:"for_me"`
	Trouble string   `json:"trouble,omitempty"`
	Answers []Answer `json:"answers"`
	Readers int      `json:"readers"`
}

type Answer struct {
	From   string `json:"from"`
	At     int64  `json:"at"`
	Choice string `json:"choice"`
	Says   string `json:"says"`
}

func (net *Network) play(r Report) ([]Step, error) {
	p := net.Projects[r.Project]
	rev := net.at(r.Project, r.Revision)
	if p == nil || rev == nil || len(p.Agents) == 0 || rev.Out == nil {
		return nil, errors.New("there is no released code for this yet")
	}
	rules, err := net.agentRules(rev.Reading)
	if err != nil {
		return nil, err
	}
	w := rev.Out[p.Agents[0]]
	return Run(w.Code, rules, rev.Allow, Scene{Event: r.Event, Facts: r.Facts, Who: func(rule RuleAt, word string) ([]string, bool) {
		groups := net.settled(rev.Reading, rule.Home, word)
		if groups == nil {
			groups = net.reading(rev.Reading, w, word)
		}
		people, known := []string{}, false
		for _, g := range groups {
			ids, ok := r.Circles[g]
			known = known || ok
			for _, id := range ids {
				if !slices.Contains(people, id) {
					people = append(people, id)
				}
			}
		}
		return people, known
	}})
}

func reaches(s Step, id string) bool {
	return s.State == "done" && slices.ContainsFunc(s.Args, func(a any) bool {
		l, ok := a.([]any)
		return ok && slices.Contains(l, any(id))
	})
}

func (n *Node) report(c *Character, r Report, days float64) (*Happening, error) {
	net := n.network()
	p := net.Projects[r.Project]
	if p == nil || p.member(c.ID()) == nil {
		return nil, errors.New("you can only report what happens in a project you are in")
	}
	rev := p.running(net.Now)
	if rev == nil {
		return nil, errors.New("the agents have not released any code here yet, so nothing can run")
	}
	r.Type, r.Revision = "report", rev.N
	given := r.Circles
	r.Circles = map[string][]string{"founder": {p.Founder}, "members": {}, "voters": {}, "newcomer": {}, "reporter": {c.ID()}}
	voters := net.voters(p, net.policy(p))
	for _, m := range p.Members {
		r.Circles["members"] = append(r.Circles["members"], m.ID)
		if _, ok := voters[m.ID]; ok {
			r.Circles["voters"] = append(r.Circles["voters"], m.ID)
		} else {
			r.Circles["newcomer"] = append(r.Circles["newcomer"], m.ID)
		}
	}
	readers := map[string]bool{c.ID(): true}
	for group, people := range given {
		r.Circles[group] = []string{}
		for _, who := range people {
			id := ""
			for _, m := range p.Members {
				if m.ID == who || net.name(m.ID) == who {
					id = m.ID
				}
			}
			if id == "" {
				return nil, fmt.Errorf("%s is not in %s", who, r.Project)
			}
			r.Circles[group] = append(r.Circles[group], id)
			readers[id] = true
		}
	}
	steps, err := net.play(r)
	if err != nil {
		return nil, err
	}
	for _, m := range p.Members {
		readers[m.ID] = readers[m.ID] || slices.ContainsFunc(steps, func(s Step) bool { return reaches(s, m.ID) })
	}
	l, err := n.send(c, readers, days, r)
	if err != nil {
		return nil, err
	}
	return &Happening{ID: l.ID, Steps: steps, Report: r}, nil
}

func (n *Node) send(c *Character, readers map[string]bool, days float64, r Report) (*Letter, error) {
	net, boxes := n.network(), []string{}
	for id, in := range readers {
		if p := net.People[id]; in && p != nil && !p.Gone {
			boxes = append(boxes, p.Box)
		}
	}
	slices.Sort(boxes)
	now := n.now()
	l, err := writeLetter(c, boxes, now, now+int64(min(max(days, 0.01), 60)*float64(day)), r)
	if err == nil {
		_, err = n.store.AddLetters(now, l)
	}
	return l, err
}

func (n *Node) happenings(c *Character) []*Happening {
	net := n.network()
	out := []*Happening{}
	byID := map[string]*Happening{}
	for _, l := range n.store.Letters() {
		var r Report
		if l.Expires <= n.now() || !l.open(c, &r) || net.Projects[r.Project] == nil || net.People[l.From] == nil {
			continue
		}
		if r.Type == "answer" {
			if h := byID[r.About]; h != nil {
				h.Answers = append(h.Answers, Answer{l.From, l.Time, r.Choice, r.Says})
			}
			continue
		}
		h := &Happening{ID: l.ID, From: l.From, At: l.Time, Expires: l.Expires, Report: r, Answers: []Answer{}, ForMe: []int{}, Readers: len(l.Locks)}
		steps, err := net.play(r)
		if err != nil {
			h.Trouble = err.Error()
		}
		h.Steps = steps
		for i, s := range steps {
			if reaches(s, c.ID()) {
				h.ForMe = append(h.ForMe, i)
			}
		}
		byID[l.ID] = h
		out = append(out, h)
	}
	slices.Reverse(out)
	return out
}

func (n *Node) answer(c *Character, about, choice, says string) error {
	for _, h := range n.happenings(c) {
		if h.ID != about {
			continue
		}
		readers := map[string]bool{h.From: true, c.ID(): true}
		for group, ids := range h.Report.Circles {
			if slices.Contains(everyday, group) {
				continue
			}
			for _, id := range ids {
				readers[id] = true
			}
		}
		for _, s := range h.Steps {
			for id := range n.network().People {
				readers[id] = readers[id] || reaches(s, id)
			}
		}
		left := float64(h.Expires-n.now()) / float64(day)
		_, err := n.send(c, readers, left, Report{Type: "answer", Project: h.Report.Project, About: about, Choice: cmp.Or(choice, "seen"), Says: says})
		return err
	}
	return errors.New("that is not on this machine, or it has been thrown away")
}

// farewell leaves every project, takes a readable copy of the private ledger,
// and clears this character from the machine.
func (n *Node) farewell(c *Character) (string, error) {
	ledger, err := c.Ledger()
	if err != nil {
		return "", err
	}
	if _, err := n.sign(c, "farewell", map[string]any{}); err != nil {
		return "", err
	}
	out := filepath.Join(n.home, "taken-with-you-"+c.ID()[:8]+".json")
	if err := writeFile(out, must(json.MarshalIndent(ledger, "", " "))); err != nil {
		return "", err
	}
	n.round() // let the others know, if anyone can be reached. Leaving never waits for it.
	n.mu.Lock()
	n.chars = slices.DeleteFunc(n.chars, func(x *Character) bool { return x == c })
	n.mu.Unlock()
	return out, os.RemoveAll(c.dir)
}
