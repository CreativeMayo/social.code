package main

// Who you are, on your own machine. A character is a signing key, a second key
// that lets others seal letters to it, and a private ledger. One machine can
// hold several characters. Nothing here is ever sent, and nothing that is sent
// says which characters share a machine.

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

type Character struct {
	Name string `json:"name"`
	Kind string `json:"kind"` // person or agent
	Seed string `json:"seed"`
	dir  string
	key  ed25519.PrivateKey
	box  *ecdh.PrivateKey
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func newCharacter(dir, name, kind string) (*Character, error) {
	seed := make([]byte, 32)
	rand.Read(seed)
	c := &Character{Name: name, Kind: kind, Seed: hex.EncodeToString(seed), dir: dir}
	c.open()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	return c, writeFile(filepath.Join(dir, "key.json"), must(json.MarshalIndent(c, "", " ")))
}

func (c *Character) open() {
	seed := must(hex.DecodeString(c.Seed))
	c.key = ed25519.NewKeyFromSeed(seed)
	c.box = must(ecdh.X25519().NewPrivateKey(must(hkdf.Key(sha256.New, seed, nil, "social.code letters", 32))))
}

func (c *Character) ID() string  { return hex.EncodeToString(c.key.Public().(ed25519.PublicKey)) }
func (c *Character) Box() string { return hex.EncodeToString(c.box.PublicKey().Bytes()) }

// The private ledger: what the questions drew out of you, who may be told if
// you go quiet, what you have carried. Encrypted with a key made from your own.

type Entry struct {
	Kind  string    `json:"kind"` // value, named-person, carried, note, draft
	At    time.Time `json:"at"`
	Ask   string    `json:"ask,omitempty"`
	Text  string    `json:"text"`
	Tag   string    `json:"tag,omitempty"`
	Hold  string    `json:"hold,omitempty"` // the value, in the person's own sentence
	Dials *Dials    `json:"dials,omitempty"`
}

// An answering machine a person has built and kept: how strongly something
// lands, how many minutes until that is half as strong, and how much is enough
// to answer at all. It only ever makes a draft. The person sends it.
type Dials struct {
	Gain float64 `json:"gain"`
	Fade float64 `json:"fade"`
	Gate float64 `json:"gate"`
}

func (c *Character) ledgerKey() []byte {
	return must(hkdf.Key(sha256.New, c.key.Seed(), nil, "social.code private ledger", 32))
}

func (c *Character) Ledger() ([]Entry, error) {
	raw, err := os.ReadFile(filepath.Join(c.dir, "ledger.sealed"))
	if errors.Is(err, os.ErrNotExist) {
		return []Entry{}, nil
	}
	if err != nil {
		return nil, err
	}
	plain, err := unseal(c.ledgerKey(), raw)
	if err != nil {
		return nil, err
	}
	var es []Entry
	return es, json.Unmarshal(plain, &es)
}

func (c *Character) SaveLedger(es []Entry) error {
	return writeFile(filepath.Join(c.dir, "ledger.sealed"), seal(c.ledgerKey(), must(json.Marshal(es))))
}

func seal(key, plain []byte) []byte {
	g := must(cipher.NewGCM(must(aes.NewCipher(key))))
	nonce := make([]byte, g.NonceSize())
	rand.Read(nonce)
	return g.Seal(nonce, nonce, plain, nil)
}

func unseal(key, sealed []byte) ([]byte, error) {
	g := must(cipher.NewGCM(must(aes.NewCipher(key))))
	if len(sealed) < g.NonceSize() {
		return nil, errors.New("too short to be sealed")
	}
	return g.Open(nil, sealed[:g.NonceSize()], sealed[g.NonceSize():], nil)
}

func writeFile(path string, data []byte) error {
	tmp := path + ".new"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
