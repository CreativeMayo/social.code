package main

// The same questions for anything that is not a screen. A voice on the phone, an
// earpiece, or a thing with two buttons sends what it heard and says what comes
// back. It needs no model and knows nothing about the social.code behind it.

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

type Turn struct {
	Say     string   `json:"say"`
	Short   string   `json:"short"`   // for a screen of one line
	Buttons []string `json:"buttons"` // the last is always skip
	ID      string   `json:"id,omitempty"`
	Waiting int      `json:"waiting"` // 0 or 1: whether there is anything, never how much
	More    bool     `json:"more"`    // there is detail to be had by saying “more”
	Done    bool     `json:"done"`
}

var ordinals = [][]string{{"1", "one", "first"}, {"2", "two", "second"}, {"3", "three", "third"}, {"4", "four", "fourth"}, {"5", "five", "fifth"}}
var reWords = regexp.MustCompile(`[\p{L}\p{N}’']+`)

func (n *Node) next(c *Character, more bool) (*Ask, Manners, error) {
	ledger, err := c.Ledger()
	if err != nil {
		return nil, Manners{}, err
	}
	asks, m := n.asks(n.network(), c, ledger, false)
	if len(asks) == 0 || m.Hushed != "" && !more {
		return nil, m, nil
	}
	return asks[0], m, nil
}

func turn(a *Ask, before string) Turn {
	t := Turn{Say: strings.TrimSpace(before + " " + a.Says), Short: a.Title, Buttons: []string{}, ID: a.ID, Waiting: 1}
	for i, c := range a.Choices {
		t.Buttons = append(t.Buttons, c.Says)
		t.Say += fmt.Sprintf(" %s: %s.", []string{"One", "Two", "Three", "Four", "Five"}[min(i, 4)], c.Says)
	}
	t.Buttons = append(t.Buttons, "skip")
	t.Say += map[bool]string{true: " Or say skip, or more.", false: " Or say skip."}[a.More != "" && !strings.Contains(before, a.More)]
	t.More = a.More != ""
	return t
}

// talk takes one turn. id is the question being answered, so an answer can
// never land on a question the person has not heard.
func (n *Node) talk(c *Character, id, heard string, more bool) (Turn, error) {
	a, m, err := n.next(c, more || id != "")
	if err != nil {
		return Turn{}, err
	}
	quiet := func(before string) Turn {
		why := "There is nothing to ask you."
		if m.Hushed != "" {
			why = m.Hushed
		}
		return Turn{Say: strings.TrimSpace(before + " " + why), Short: "Nothing now", Buttons: []string{}, Done: true}
	}
	if a == nil {
		return quiet(""), nil
	}
	heard = strings.TrimSpace(heard)
	if heard == "" || id != a.ID {
		if id != "" && id != a.ID {
			return turn(a, "That question has gone. Here is the next one."), nil
		}
		return turn(a, ""), nil
	}
	words := reWords.FindAllString(strings.ToLower(heard), -1)
	is := func(ws ...string) bool {
		return len(words) > 0 && (len(words) == 1 || len(words) <= 3 && a.Words != "must") && slices.ContainsFunc(ws, func(w string) bool { return slices.Contains(words, w) })
	}
	after := func(said string) (Turn, error) {
		next, mm, err := n.next(c, false)
		m = mm
		if err != nil || next == nil {
			t := quiet(said)
			return t, err
		}
		return turn(next, said), nil
	}
	switch {
	case is("skip", "pass", "next"):
		if err := n.replyTo(c, a.ID, "skip", ""); err != nil {
			return Turn{}, err
		}
		return after("Skipped.")
	case is("stop", "later", "bye", "enough"):
		return Turn{Say: "All right.", Short: "Later", Buttons: []string{}, Done: true}, nil
	case is("why"):
		return turn(a, a.Why), nil
	case is("more", "details") && a.More != "":
		return turn(a, a.More), nil
	case is("repeat", "again", "what", "pardon"):
		return turn(a, ""), nil
	}
	// A public answer is read back before it is signed, and there is room to say why.
	n.mu.Lock()
	unsaid, held := n.unsaid[c.ID()+a.ID]
	n.mu.Unlock()
	hold := func(v [2]string, say string) (Turn, error) {
		n.mu.Lock()
		n.unsaid[c.ID()+a.ID] = v
		n.mu.Unlock()
		return Turn{Say: say, Short: "Sign it?", Buttons: []string{"sign it", "start again", "skip"}, ID: a.ID, Waiting: 1}, nil
	}
	choice, says := "", heard
	switch {
	case held && is("sign", "yes"):
		choice, says = unsaid[0], unsaid[1]
	case held && is("start", "no", "back"):
		n.mu.Lock()
		delete(n.unsaid, c.ID()+a.ID)
		n.mu.Unlock()
		return turn(a, "All right, from the start."), nil
	case held:
		return hold([2]string{unsaid[0], heard}, fmt.Sprintf("I heard: “%s” Say sign it, say it again another way, or say start again.", heard))
	case len(a.Choices) > 0:
		hits := []int{}
		for i, x := range a.Choices {
			option := reWords.FindAllString(strings.ToLower(x.Says), -1)
			start := len(words) >= len(option) && slices.Equal(words[:len(option)], option)
			named := words
			if len(words) > 1 && slices.Contains([]string{"the", "number", "option", "answer"}, words[0]) {
				named = words[1:]
			}
			spoken := len(named) > 0 && len(named) < 3 && slices.Contains(ordinals[min(i, 4)], named[0])
			if start || spoken {
				hits = append(hits, i)
			}
		}
		if len(hits) == 0 && len(words) > 0 && len(words) < 5 { // “yes” for “yes, that’s it”
			for i, x := range a.Choices {
				if first := reWords.FindString(strings.ToLower(x.Says)); first == words[0] {
					hits = append(hits, i)
				}
			}
		}
		if len(hits) != 1 { // never guess what somebody meant
			return turn(a, "I did not catch which one."), nil
		}
		choice, says = a.Choices[hits[0]].Key, ""
		if a.Words == "can" {
			return hold([2]string{choice, ""}, fmt.Sprintf("You said: %s. If you want to say why, say it now, in your own words. If not, say sign it.", a.Choices[hits[0]].Says))
		}
	}
	n.mu.Lock()
	delete(n.unsaid, c.ID()+a.ID)
	n.mu.Unlock()
	if err := n.replyTo(c, a.ID, choice, says); err != nil {
		return Turn{}, err
	}
	if a.Private {
		return after("Kept, on your machine only.")
	}
	return after("Signed.")
}

// The pocket door. Off unless it is started with -pocket. It lets one small
// thing, holding the word this machine made for it, ask for the next question
// and answer it. It can do nothing else.
func (n *Node) pocketKey() (string, error) {
	path := filepath.Join(n.home, "pocket")
	if raw, err := os.ReadFile(path); err == nil && len(raw) == 32 {
		return string(raw), nil
	}
	b := make([]byte, 16)
	rand.Read(b)
	key := hex.EncodeToString(b)
	return key, writeFile(path, []byte(key))
}

func (n *Node) pocket(key, as string) http.Handler {
	mux := http.NewServeMux()
	files, _ := fs.Sub(ui, "ui")
	page := func(name string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) { http.ServeFileFS(w, r, files, name) }
	}
	mux.HandleFunc("GET /{key}/", page("pocket.html"))
	mux.HandleFunc("GET /{key}/pocket.js", page("pocket.js"))
	mux.HandleFunc("GET /{key}/gabarito.woff2", page("gabarito.woff2"))
	mux.HandleFunc("POST /{key}/talk", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID, Heard string
			More      bool
		}
		c, err := n.as(as)
		if err == nil {
			err = json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&in)
		}
		var t Turn
		if err == nil {
			t, err = n.talk(c, in.ID, in.Heard, in.More)
		}
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		n.reply(w, t)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, _, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/")
		if subtle.ConstantTimeCompare([]byte(got), []byte(key)) != 1 {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		mux.ServeHTTP(w, r)
	})
}
