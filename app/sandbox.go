package main

// Runs what the agents wrote. The code is handed three things: act, to ask for
// an action, who, to ask who a word covers, and facts, to ask what was reported.
// It has no clock, no chance, no network and no files, so every machine that
// runs it on the same report gets the same answer and can check the others.

import (
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/dop251/goja"
)

type Because struct {
	Project  string `json:"project"`
	Revision int    `json:"revision"`
	Rule     string `json:"rule"`
}

type Step struct {
	Action  string  `json:"action"`
	Args    []any   `json:"args"`
	Because Because `json:"because"`
	State   string  `json:"state"` // done, or why not
}

func (s Step) String() string {
	b, _ := json.Marshal(s.Args)
	return s.Action + " " + string(b) + " " + s.State
}

type RuleAt struct {
	Rule
	Home Because `json:"home"`
}

type Scene struct {
	Event []any                                           `json:"event"`
	Facts map[string]any                                  `json:"facts"`
	Who   func(rule RuleAt, word string) ([]string, bool) `json:"-"`
}

const (
	maxSteps = 60
	maxTime  = 2 * time.Second // far more than any rule needs, so that slow and fast machines agree
)

// Run returns the steps, and an error when the code itself is at fault.
func Run(code string, rules []RuleAt, allow []string, scene Scene) (steps []Step, err error) {
	vm := goja.New()
	stop := time.AfterFunc(maxTime, func() { vm.Interrupt("it ran for too long") })
	defer stop.Stop()
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("the code broke: %v", r)
		}
	}()
	vm.SetMaxCallStackSize(200)
	for _, gone := range []string{"Date", "eval", "Function"} {
		vm.GlobalObject().Delete(gone)
	}
	vm.Set("rules", vm.NewObject())
	if _, err := vm.RunString(`for (const f of [function () {}, function* () {}, async function () {}]) Object.defineProperty(Object.getPrototypeOf(f), "constructor", { value: undefined }); delete Math.random; ` + "\n" + code); err != nil {
		return nil, fmt.Errorf("the code does not run: %v", err)
	}
	table, ok := vm.Get("rules").(*goja.Object)
	if !ok {
		return nil, fmt.Errorf("the code replaced the table of rules")
	}
	written := map[string]goja.Callable{}
	for _, name := range table.Keys() {
		fn, ok := goja.AssertFunction(table.Get(name))
		if !ok || !slices.ContainsFunc(rules, func(r RuleAt) bool { return r.Name == name }) {
			return nil, fmt.Errorf("the code has something called %s that no rule asked for", name)
		}
		written[name] = fn
	}
	for _, r := range rules {
		if written[r.Name] == nil {
			return nil, fmt.Errorf("the code leaves out the rule %s", r.Name)
		}
	}
	type held struct{}
	var send func(event []any) error
	send = func(event []any) error {
		for _, rule := range rules {
			if len(event) == 0 || !slices.ContainsFunc(rule.Whens, func(w Call) bool { return w.Target == event[0] && len(event) > len(w.Args) }) {
				continue
			}
			note := func(action, state string, args ...any) bool {
				if len(steps) >= maxSteps {
					return false
				}
				if args == nil {
					args = []any{}
				}
				steps = append(steps, Step{action, args, rule.Home, state})
				return true
			}
			var next [][]any
			act := func(c goja.FunctionCall) goja.Value {
				action := c.Argument(0).String()
				args := []any{}
				for _, a := range c.Arguments[min(1, len(c.Arguments)):] {
					args = append(args, plain(a.Export()))
				}
				state := "done"
				if !slices.ContainsFunc(rule.Thens, func(t Call) bool { return t.Target == action }) {
					state = "refused, the rule does not ask for it"
				} else if !slices.Contains(allow, action) {
					state = "refused, this project does not allow it"
				}
				if strings.HasPrefix(action, "witness.") && len(args) > 0 {
					if l, ok := args[0].([]any); ok && len(l) == 0 {
						return goja.Undefined() // calling nobody is doing nothing
					}
				}
				if note(action, state, args...) && state == "done" {
					next = append(next, append([]any{action}, args...))
				}
				return goja.Undefined()
			}
			who := func(c goja.FunctionCall) goja.Value {
				word := c.Argument(0).String()
				people, ok := scene.Who(rule, word)
				if !ok {
					note("hold", "held, nobody has said who counts as "+word)
					panic(vm.ToValue(held{}))
				}
				return vm.ToValue(people)
			}
			facts := func(c goja.FunctionCall) goja.Value {
				name := c.Argument(0).String()
				v, ok := scene.Facts[name]
				if !ok || v == nil {
					note("hold", "held, the report does not say "+spaced(name))
					panic(vm.ToValue(held{}))
				}
				return vm.ToValue(v)
			}
			// The same shuffle on every machine: each person's place comes from
			// their name and what the event is about, not from chance.
			draw := func(c goja.FunctionCall) goja.Value {
				var people []string
				vm.ExportTo(c.Argument(0), &people)
				people = slices.Clone(people)
				seed := digest(event[1:])
				sort.Slice(people, func(i, j int) bool { return digest(seed, people[i]) < digest(seed, people[j]) })
				return vm.ToValue(people)
			}
			vm.Set("draw", draw)
			before := len(steps)
			_, err := written[rule.Name](goja.Undefined(), vm.ToValue(event), vm.ToValue(facts), vm.ToValue(act), vm.ToValue(who))
			if ex, ok := err.(*goja.Exception); ok {
				if _, isHeld := ex.Value().Export().(held); isHeld {
					// A rule that could not be finished does nothing at all.
					hold := steps[len(steps)-1]
					steps, next, err = append(steps[:before], hold), nil, nil
				}
			}
			if err != nil {
				return fmt.Errorf("%s breaks on %v: %v", rule.Name, event, err)
			}
			for _, e := range next {
				if err := send(e); err != nil {
					return err
				}
			}
		}
		return nil
	}
	return steps, send(scene.Event)
}

func plain(v any) any {
	var out any
	if json.Unmarshal(must(json.Marshal(v)), &out) != nil {
		return nil
	}
	return out
}

// A trial is a report about nobody. Each word stands for itself, so two
// agents' code can be compared, and people's cases checked, without naming anyone.
type Trial struct {
	Says  string         `json:"says"`
	Event []any          `json:"event"`
	Facts map[string]any `json:"facts"`
}

type Reason struct {
	Kind     string              `json:"kind"` // word, difference, not-allowed, case, broken
	Word     string              `json:"word,omitempty"`
	Rule     string              `json:"rule,omitempty"`
	Trial    *Trial              `json:"trial,omitempty"`
	Readings map[string][]string `json:"readings,omitempty"` // agent -> what it reads, or does
	Says     string              `json:"says"`
}

type Case struct {
	ID    string         `json:"id"`
	By    string         `json:"by"`
	At    int64          `json:"at"`
	Says  string         `json:"says"`
	Event []any          `json:"event"`
	Facts map[string]any `json:"facts"`
	Must  []Expect       `json:"must"`
	From  int            `json:"from"` // the revision it starts to apply at
}

type Expect struct {
	Action  string   `json:"action"`
	Reaches []string `json:"reaches,omitempty"`
	Never   bool     `json:"never,omitempty"`
}

func shown(steps []Step) []string {
	out := []string{}
	for _, s := range steps {
		if s.Action == "hold" {
			out = append(out, "holds "+s.Because.Rule+": "+strings.TrimPrefix(s.State, "held, "))
			continue
		}
		var parts []string
		for _, a := range s.Args {
			if l, ok := a.([]any); ok {
				var names []string
				for _, x := range l {
					names = append(names, fmt.Sprint(x))
				}
				sort.Strings(names)
				parts = append(parts, strings.Join(names, " and "))
			} else {
				parts = append(parts, fmt.Sprint(a))
			}
		}
		line := spaced(s.Action) + ": " + strings.Join(parts, ", ")
		if s.State != "done" {
			line += " (" + s.State + ")"
		}
		out = append(out, line)
	}
	if len(out) == 0 {
		out = []string{"does nothing"}
	}
	return out
}
