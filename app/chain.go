package main

// What everybody can see. Each character signs its own chain of public
// statements, and each statement names the one before it, so nothing can be
// slipped in, dropped or changed without it showing. Machines copy chains from
// each other. There is no mining and no coin: whose yes counts is worked out
// inside each project, by that project's own rule.

import (
	"bufio"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"crypto/ecdh"
	"crypto/hkdf"
)

type Event struct {
	Author string          `json:"author"`
	Seq    int             `json:"seq"`
	Prev   string          `json:"prev"`
	Time   int64           `json:"time"` // milliseconds, as the author's machine had it
	Kind   string          `json:"kind"`
	Body   json.RawMessage `json:"body"`
	ID     string          `json:"id"`
	Sig    string          `json:"sig"`
}

func digest(parts ...any) string {
	h := sha256.Sum256(must(json.Marshal(parts)))
	return hex.EncodeToString(h[:])
}

func (e *Event) hash() string {
	return digest("social.code/1", e.Author, e.Seq, e.Prev, e.Time, e.Kind, string(e.Body))
}

func verify(author, id, sig string) bool {
	pub, err1 := hex.DecodeString(author)
	raw, err2 := base64.StdEncoding.DecodeString(sig)
	return err1 == nil && err2 == nil && len(pub) == ed25519.PublicKeySize && ed25519.Verify(pub, []byte(id), raw)
}

const maxBody = 256 << 10

// Letters are for the people in a plan, not for everyone. A letter is sealed to
// each reader, is never part of a chain, and is thrown away when it expires.
type Letter struct {
	ID      string            `json:"id"`
	From    string            `json:"from"`
	Time    int64             `json:"time"`
	Expires int64             `json:"expires"`
	Once    string            `json:"once"` // the one-time key it was sealed with
	Locks   map[string]string `json:"locks"`
	Sealed  string            `json:"sealed"`
	Sig     string            `json:"sig"`
}

func (l *Letter) hash() string {
	return digest("social.code/letter/1", l.From, l.Time, l.Expires, l.Once, l.Locks, l.Sealed)
}

const maxLetterLife = 62 * 24 * time.Hour

func lockKey(priv *ecdh.PrivateKey, pub string) ([]byte, error) {
	raw, err := hex.DecodeString(pub)
	if err != nil {
		return nil, err
	}
	p, err := ecdh.X25519().NewPublicKey(raw)
	if err != nil {
		return nil, err
	}
	shared, err := priv.ECDH(p)
	if err != nil {
		return nil, err
	}
	return hkdf.Key(sha256.New, shared, nil, "social.code lock", 32)
}

func writeLetter(c *Character, readers []string, now, expires int64, body any) (*Letter, error) {
	key := make([]byte, 32)
	rand.Read(key)
	once := must(ecdh.X25519().GenerateKey(rand.Reader))
	l := &Letter{From: c.ID(), Time: now, Expires: expires, Once: hex.EncodeToString(once.PublicKey().Bytes()), Locks: map[string]string{}}
	for _, box := range readers {
		k, err := lockKey(once, box)
		if err != nil {
			return nil, err
		}
		l.Locks[box] = base64.StdEncoding.EncodeToString(seal(k, key))
	}
	l.Sealed = base64.StdEncoding.EncodeToString(seal(key, must(json.Marshal(body))))
	l.ID = l.hash()
	l.Sig = base64.StdEncoding.EncodeToString(ed25519.Sign(c.key, []byte(l.ID)))
	return l, nil
}

func (l *Letter) open(c *Character, into any) bool {
	lock, ok := l.Locks[c.Box()]
	if !ok {
		return false
	}
	k, err := lockKey(c.box, l.Once)
	if err != nil {
		return false
	}
	raw, _ := base64.StdEncoding.DecodeString(lock)
	key, err := unseal(k, raw)
	if err != nil || len(key) != 32 {
		return false
	}
	sealed, _ := base64.StdEncoding.DecodeString(l.Sealed)
	plain, err := unseal(key, sealed)
	return err == nil && json.Unmarshal(plain, into) == nil
}

// Store keeps one machine's copy of the public chains and the live letters.
type Store struct {
	mu      sync.RWMutex
	dir     string
	chains  map[string][]*Event
	letters map[string]*Letter
	version int
	forked  map[string]string // authors who signed two different statements for one place
}

func openStore(dir string) (*Store, error) {
	s := &Store{dir: dir, chains: map[string][]*Event{}, letters: map[string]*Letter{}, forked: map[string]string{}}
	if dir == "" {
		return s, nil
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	f, err := os.Open(filepath.Join(dir, "public.jsonl"))
	if err == nil {
		defer f.Close()
		scan := bufio.NewScanner(f)
		scan.Buffer(nil, 4*maxBody)
		for scan.Scan() {
			var e Event
			if json.Unmarshal(scan.Bytes(), &e) == nil { // a torn last line is copied again later
				s.add(&e)
			}
		}
	}
	if raw, err := os.ReadFile(filepath.Join(dir, "letters.json")); err == nil {
		json.Unmarshal(raw, &s.letters)
	}
	return s, nil
}

func (s *Store) add(e *Event) (bool, error) {
	if len(e.Body) > maxBody || e.hash() != e.ID || !verify(e.Author, e.ID, e.Sig) {
		return false, errors.New("this statement was changed after it was signed, or was never signed")
	}
	chain := s.chains[e.Author]
	switch {
	case e.Seq >= 1 && e.Seq <= len(chain):
		if chain[e.Seq-1].ID != e.ID {
			s.forked[e.Author] = e.ID
			return false, fmt.Errorf("two different statements signed for place %d of one chain; the first one seen is kept", e.Seq)
		}
		return false, nil
	case e.Seq != len(chain)+1:
		return false, errors.New("there is a gap before this statement")
	}
	prev, last := "", int64(0)
	if len(chain) > 0 {
		prev, last = chain[len(chain)-1].ID, chain[len(chain)-1].Time
	}
	if e.Prev != prev || e.Time < last {
		return false, errors.New("this statement does not follow the one before it")
	}
	s.chains[e.Author] = append(chain, e)
	s.version++
	return true, nil
}

// Add checks a statement and keeps it.
func (s *Store) Add(es ...*Event) (n int, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out strings.Builder
	for _, e := range es {
		fresh, bad := s.add(e)
		if bad != nil && err == nil {
			err = bad
		}
		if fresh {
			n++
			out.Write(must(json.Marshal(e)))
			out.WriteByte('\n')
		}
	}
	if n > 0 && s.dir != "" {
		f, ferr := os.OpenFile(filepath.Join(s.dir, "public.jsonl"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		if ferr != nil {
			return n, ferr
		}
		defer f.Close()
		if _, ferr = f.WriteString(out.String()); ferr != nil {
			return n, ferr
		}
	}
	return n, err
}

// Sign adds a statement to a character's own chain. Its time is never earlier
// than anything this machine has already seen, so an answer follows its question.
func (s *Store) Sign(c *Character, now int64, kind string, body any) (*Event, error) {
	s.mu.RLock()
	for _, chain := range s.chains {
		if t := chain[len(chain)-1].Time; t >= now {
			now = t + 1
		}
	}
	chain := s.chains[c.ID()]
	e := &Event{Author: c.ID(), Seq: len(chain) + 1, Time: now, Kind: kind, Body: must(json.Marshal(body))}
	if len(chain) > 0 {
		e.Prev = chain[len(chain)-1].ID
	}
	s.mu.RUnlock()
	e.ID = e.hash()
	e.Sig = base64.StdEncoding.EncodeToString(ed25519.Sign(c.key, []byte(e.ID)))
	_, err := s.Add(e)
	return e, err
}

func (s *Store) AddLetters(now int64, ls ...*Letter) (n int, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, l := range ls {
		if s.letters[l.ID] != nil || l.Expires <= now {
			continue
		}
		if l.Expires-l.Time > maxLetterLife.Milliseconds() || len(l.Sealed) > 2*maxBody || len(l.Locks) > 500 ||
			l.hash() != l.ID || !verify(l.From, l.ID, l.Sig) {
			err = errors.New("this letter was changed after it was signed, or is too big, or lasts too long")
			continue
		}
		s.letters[l.ID] = l
		n++
	}
	return n, errors.Join(err, s.saveLetters(n > 0))
}

func (s *Store) saveLetters(changed bool) error {
	if !changed {
		return nil
	}
	s.version++
	if s.dir == "" {
		return nil
	}
	return writeFile(filepath.Join(s.dir, "letters.json"), must(json.Marshal(s.letters)))
}

// Bin throws away every letter whose time has passed.
func (s *Store) Bin(now int64) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for id, l := range s.letters {
		if l.Expires <= now {
			delete(s.letters, id)
			n++
		}
	}
	s.saveLetters(n > 0)
	return n
}

func (s *Store) Version() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.version
}

// Heads is a short fingerprint of everything public. Two machines that show the
// same one hold exactly the same statements.
func (s *Store) Heads() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	heads := map[string]string{}
	for a, c := range s.chains {
		heads[a] = c[len(c)-1].ID
	}
	return digest(heads)[:12]
}

func (s *Store) Have() map[string]int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	have := map[string]int{}
	for a, c := range s.chains {
		have[a] = len(c)
	}
	return have
}

// Missing lists what a machine that has `have` has not seen.
func (s *Store) Missing(have map[string]int, letters []string) (es []*Event, ls []*Letter) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for a, c := range s.chains {
		if n := have[a]; n >= 0 && n < len(c) {
			es = append(es, c[n:]...)
		}
	}
	sort.Slice(es, func(i, j int) bool {
		return es[i].Author < es[j].Author || es[i].Author == es[j].Author && es[i].Seq < es[j].Seq
	})
	known := map[string]bool{}
	for _, id := range letters {
		known[id] = true
	}
	for id, l := range s.letters {
		if !known[id] {
			ls = append(ls, l)
		}
	}
	return es, ls
}

// All returns every public statement in one order that every machine agrees on.
func (s *Store) All() []*Event {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var es []*Event
	for _, c := range s.chains {
		es = append(es, c...)
	}
	sort.Slice(es, func(i, j int) bool {
		return es[i].Time < es[j].Time || es[i].Time == es[j].Time && es[i].ID < es[j].ID
	})
	return es
}

func (s *Store) Letters() []*Letter {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var ls []*Letter
	for _, l := range s.letters {
		ls = append(ls, l)
	}
	sort.Slice(ls, func(i, j int) bool { return ls[i].Time < ls[j].Time || ls[i].Time == ls[j].Time && ls[i].ID < ls[j].ID })
	return ls
}
