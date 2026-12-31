package main

// Reads social.code. The grammar is the one in example/social_code.py, with
// three proposed additions that give an agent something to interpret:
//
//	fact late "how many days past the due date"     something a report can state
//	given "Only if it is late."                     a condition in plain words
//	because "A tool in a drawer is no use."         why the rule is there

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

const (
	nameP    = `[a-z][a-z0-9_]*`
	projectP = `[a-z0-9][a-z0-9_-]*`
	dottedP  = `[a-zA-Z_][A-Za-z0-9_]*(?:\.[A-Za-z_][A-Za-z0-9_]*)*`
)

var (
	reRule    = regexp.MustCompile(`^rule (` + nameP + `)\s*:$`)
	reProject = regexp.MustCompile(`^project (` + projectP + `) revision ([1-9]\d*)(?: from (` + projectP + `) revision ([1-9]\d*))?$`)
	reStated  = regexp.MustCompile(`^axiom (` + nameP + `) "([^"]+)"$`)
	reTaken   = regexp.MustCompile(`^axiom (` + nameP + `) from (` + projectP + `) revision ([1-9]\d*)$`)
	reBorrow  = regexp.MustCompile(`^means (` + nameP + `) from (` + nameP + `)$`)
	reMeans   = regexp.MustCompile(`^means (` + nameP + `)((?: ` + nameP + `)+)$`)
	reFact    = regexp.MustCompile(`^fact (` + nameP + `) "([^"]+)"$`)
	reQuoted  = regexp.MustCompile(`^"([^"]+)"$`)
	reDotted  = regexp.MustCompile(`^` + dottedP)
	reToken   = regexp.MustCompile(`^\s+(?:"([^"]*)"|(-?[0-9]+(?:\.[0-9]+)?)|(` + dottedP + `))(?:\s|$)`)
	reGroup   = regexp.MustCompile(`^[a-z0-9_-]+(/[a-z0-9_-]+)*$`)
	reSlug    = regexp.MustCompile(`^` + projectP + `$`)
)

type Arg struct {
	Word string  `json:"word,omitempty"` // a bare word: caught by a when, or a group of people
	Text string  `json:"text,omitempty"`
	Num  float64 `json:"num,omitempty"`
	Kind string  `json:"kind"` // word, text or number
}

type Call struct {
	Target string `json:"target"`
	Args   []Arg  `json:"args"`
	Line   int    `json:"line"`
}

type Rule struct {
	Name    string   `json:"name"`
	Line    int      `json:"line"`
	Whens   []Call   `json:"whens"`
	Thens   []Call   `json:"thens"`
	Given   []string `json:"given,omitempty"`
	Because string   `json:"because,omitempty"`
	Layer   string   `json:"layer"`
}

type Axiom struct {
	Name     string `json:"name"`
	Text     string `json:"text,omitempty"`
	Project  string `json:"project,omitempty"`
	Revision int    `json:"revision,omitempty"`
}

type Fact struct {
	Name string `json:"name"`
	Says string `json:"says"`
}

type Reading struct {
	Project  string              `json:"project"`
	Revision int                 `json:"revision"`
	From     *Axiom              `json:"from,omitempty"`
	Axioms   []Axiom             `json:"axioms"`
	Facts    []Fact              `json:"facts"`
	Means    map[string][]string `json:"means"`
	Borrowed map[string]string   `json:"borrowed,omitempty"` // word -> the axiom it is taken from
	Rules    []Rule              `json:"rules"`
}

func (r *Reading) axiom(name string) *Axiom {
	for i := range r.Axioms {
		if r.Axioms[i].Name == name {
			return &r.Axioms[i]
		}
	}
	return nil
}

func Parse(text string) (*Reading, error) {
	r := &Reading{Means: map[string][]string{}, Borrowed: map[string]string{}, Axioms: []Axiom{}, Facts: []Fact{}, Rules: []Rule{}}
	var rule *Rule
	for i, raw := range strings.Split(strings.ReplaceAll(text, "\r", ""), "\n") {
		n, line := i+1, strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fail := func(why string) error { return fmt.Errorf("line %d: %s", n, why) }
		if raw[0] == ' ' || raw[0] == '\t' {
			if rule == nil {
				return nil, fail("this clause has no rule above it")
			}
			if err := clause(rule, line, n); err != nil {
				return nil, fail(err.Error())
			}
			continue
		}
		rule = nil
		if m := reRule.FindStringSubmatch(line); m != nil {
			for _, have := range r.Rules {
				if have.Name == m[1] {
					return nil, fail(m[1] + " is already defined")
				}
			}
			r.Rules = append(r.Rules, Rule{Name: m[1], Line: n, Layer: "conscious"})
			rule = &r.Rules[len(r.Rules)-1]
		} else if m := reProject.FindStringSubmatch(line); m != nil {
			if r.Project != "" {
				return nil, fail("one project line per file")
			}
			r.Project = m[1]
			r.Revision, _ = strconv.Atoi(m[2])
			if m[3] != "" {
				rev, _ := strconv.Atoi(m[4])
				r.From = &Axiom{Project: m[3], Revision: rev}
			}
		} else if m := reStated.FindStringSubmatch(line); m != nil && r.axiom(m[1]) == nil {
			r.Axioms = append(r.Axioms, Axiom{Name: m[1], Text: m[2]})
		} else if m := reTaken.FindStringSubmatch(line); m != nil && r.axiom(m[1]) == nil {
			rev, _ := strconv.Atoi(m[3])
			r.Axioms = append(r.Axioms, Axiom{Name: m[1], Project: m[2], Revision: rev})
		} else if m := reBorrow.FindStringSubmatch(line); m != nil {
			if a := r.axiom(m[2]); a == nil || a.Project == "" {
				return nil, fail(m[2] + " is not an axiom taken from another project")
			}
			r.Borrowed[m[1]] = m[2]
		} else if m := reMeans.FindStringSubmatch(line); m != nil && r.Means[m[1]] == nil {
			r.Means[m[1]] = strings.Fields(m[2])
		} else if m := reFact.FindStringSubmatch(line); m != nil {
			r.Facts = append(r.Facts, Fact{m[1], m[2]})
		} else {
			return nil, fail("cannot read " + strconv.Quote(line) + ", or it is already defined")
		}
	}
	if r.Project == "" {
		return nil, fmt.Errorf("line 1: start with: project NAME revision 1")
	}
	for _, rule := range r.Rules {
		if len(rule.Whens) == 0 || len(rule.Thens) == 0 {
			return nil, fmt.Errorf("line %d: %s needs a when and a then", rule.Line, rule.Name)
		}
	}
	return r, nil
}

func clause(rule *Rule, line string, n int) error {
	kind, rest, _ := strings.Cut(line, " ")
	rest = strings.TrimSpace(rest)
	quoted := reQuoted.FindStringSubmatch(rest)
	switch {
	case kind == "@layer" && (rest == "public" || rest == "conscious" || rest == "unconscious"):
		rule.Layer = rest
	case kind == "@scale" && len(rest) == 3 && strings.HasPrefix(rest, "ss") && rest[2] <= '4':
	case kind == "@group" && reGroup.MatchString(rest):
	case kind == "given" && quoted != nil:
		rule.Given = append(rule.Given, quoted[1])
	case kind == "because" && quoted != nil:
		rule.Because = quoted[1]
	case (kind == "when" || kind == "then") && reDotted.MatchString(rest):
		call := Call{Target: reDotted.FindString(rest), Line: n, Args: []Arg{}}
		for at := rest[len(call.Target):]; strings.TrimSpace(at) != ""; {
			m := reToken.FindStringSubmatchIndex(at + " ")
			if m == nil {
				return fmt.Errorf("cannot read %q", strings.TrimSpace(at))
			}
			switch {
			case m[2] >= 0:
				call.Args = append(call.Args, Arg{Kind: "text", Text: at[m[2]:m[3]]})
				at = at[m[3]+1:]
			case m[4] >= 0:
				num, _ := strconv.ParseFloat(at[m[4]:m[5]], 64)
				call.Args = append(call.Args, Arg{Kind: "number", Num: num})
				at = at[m[5]:]
			case strings.Contains(at[m[6]:m[7]], "."): // the name of an event, not a group of people
				call.Args = append(call.Args, Arg{Kind: "text", Text: at[m[6]:m[7]]})
				at = at[m[7]:]
			default:
				call.Args = append(call.Args, Arg{Kind: "word", Word: at[m[6]:m[7]]})
				at = at[m[7]:]
			}
		}
		if kind == "when" {
			rule.Whens = append(rule.Whens, call)
		} else {
			rule.Thens = append(rule.Thens, call)
		}
	default:
		return fmt.Errorf("cannot read %q", line)
	}
	return nil
}

func spaced(s string) string { return strings.NewReplacer(".", " ", "_", " ").Replace(s) }

func number(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }

func (r Rule) caught() map[string]bool {
	c := map[string]bool{}
	for _, w := range r.Whens {
		for _, a := range w.Args {
			if a.Kind == "word" {
				c[a.Word] = true
			}
		}
	}
	return c
}

// Aloud says a rule in a plain sentence, so it can be heard by someone who has
// never seen social.code. It adds nothing that the rule does not say.
func (r Rule) Aloud(settled func(string) []string) string {
	caught, whens, thens := r.caught(), []string{}, []string{}
	for _, w := range r.Whens {
		s := "“" + spaced(w.Target) + "”"
		if len(w.Args) > 0 {
			var about []string
			for _, a := range w.Args {
				about = append(about, "the "+spaced(a.Word+a.Text))
			}
			s += " happens, with " + strings.Join(about, " and ")
		} else {
			s += " happens"
		}
		whens = append(whens, s)
	}
	for _, t := range r.Thens {
		var who, what []string
		for _, a := range t.Args {
			switch {
			case a.Kind == "number":
				what = append(what, number(a.Num))
			case a.Kind == "text":
				what = append(what, "“"+a.Text+"”")
			case caught[a.Word]:
				what = append(what, "the "+spaced(a.Word))
			default:
				g := spaced(a.Word)
				if m := settled(a.Word); len(m) > 0 && !(len(m) == 1 && m[0] == a.Word) {
					g += " (meaning " + spaced(strings.Join(m, " and ")) + ")"
				}
				who = append(who, g)
			}
		}
		s := spaced(t.Target)
		if len(who) > 0 {
			s += " to " + strings.Join(who, " and ")
		}
		if len(what) > 0 {
			s += ": " + strings.Join(what, ", ")
		}
		thens = append(thens, s)
	}
	out := "When " + strings.Join(whens, ", or when ") + ", the agents do this: " + strings.Join(thens, "; then ") + "."
	for _, g := range r.Given {
		out += " " + g
	}
	if r.Because != "" {
		out += " Why: " + r.Because
	}
	return out
}
