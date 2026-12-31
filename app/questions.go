package main

// Drawing your own values out of you. The questions put you in a small
// situation. What you answer stays in your private ledger, on your machine.

import (
	"fmt"
	"slices"
	"strings"
)

type Question struct {
	Tag string   `json:"tag"`
	Ask string   `json:"ask"`
	Try []string `json:"try"` // ways it could go, to push against
}

var questions = []Question{
	{"rest", "A friend asks for help on the one evening you had kept empty. Nothing is on fire. What do you do, and what does it cost you?", []string{"I go. An empty evening can move.", "I say no and don't explain.", "I say no and feel bad for two days."}},
	{"honesty", "Someone you like shows you something they made. It isn't good. They haven't asked what you think.", []string{"I say nothing unless they ask.", "I tell them one true thing I'd change.", "I find the good part and mean it."}},
	{"debt", "You helped someone move house in the spring. Now you need a hand and they've gone quiet. Do they owe you?", []string{"Yes, and I'd say so.", "No. Help isn't a loan.", "No, but I'd remember."}},
	{"belonging", "A new person at the table laughs at the wrong moment and everyone notices. What do you do in the next ten seconds?", []string{"Laugh with them.", "Carry on as if nothing happened.", "Bring them in with a question."}},
	{"courage", "The group agrees on something you think is wrong, and it would be easier to let it pass. When do you speak?", []string{"Straight away, whatever the mood.", "Later, to one person.", "Only if someone will be hurt by it."}},
	{"craft", "Something you mended works, but only you can see that it is ugly inside. Do you open it up again?", []string{"Yes. I'd know.", "No. It works, and there's the next thing.", "Depends who it's for."}},
	{"fairness", "Two people want the last place. One asked first. The other needs it more. Who gets it, and who should decide?", []string{"First come, first served.", "Whoever needs it.", "They should sort it out between them."}},
	{"privacy", "You notice a friend has stopped doing something they used to love. Do you mention it?", []string{"Yes. Being noticed is a kindness.", "No. They'd tell me if they wanted to.", "I'd do it with them, and not say why."}},
	{"loyalty", "Someone who isn't there is being talked about, and it's true. What do you do?", []string{"Say what I'd say with them in the room.", "Change the subject.", "Join in. It's true."}},
	{"play", "When did you last do something badly and enjoy it? What made that all right?", nil},
	{"grief", "Someone you know has lost a person. A month has gone by and everyone has stopped mentioning it. What do you do?", []string{"Say the name out loud.", "Bring food and talk about something else.", "Wait for them to bring it up."}},
	{"money", "The plan costs more than one person can manage, and you're nearly sure who. What would you want done if it were you?", []string{"Quietly make the plan cheaper.", "Ask me straight, alone.", "Leave it. I'd say if it mattered."}},
	{"authority", "A rule you helped write turns out to be wrong for one person. Do you bend it for them, or change it for everyone?", []string{"Bend it, and don't make a fuss.", "Change it. A bent rule is a secret.", "Neither. Rules only help if they hold."}},
	{"time", "What do you protect that nobody has ever asked you about?", nil},
	{"forgiveness", "Someone let you down and has apologised properly. A month later you're still careful with them. Is that fair?", []string{"Yes. Sorry isn't a reset.", "No. If I accepted it, it's done.", "It's honest, and I should tell them."}},
	{"difference", "Which thing that all your friends seem to agree about do you not quite agree with?", nil},
}

// nextQuestion leans towards what is happening around you: first a condition
// your own projects live under, then whatever you have not been asked yet.
func (n *Network) nextQuestion(id string, ledger []Entry) Question {
	asked := map[string]bool{}
	for _, e := range ledger {
		asked[e.Ask] = true
	}
	answered := 0
	for _, e := range ledger {
		if e.Kind == "value" {
			answered++
		}
	}
	if answered%3 == 2 {
		for _, name := range n.Order {
			p := n.Projects[name]
			if p.member(id) == nil {
				continue
			}
			for _, r := range p.current().Reading.Rules {
				for _, g := range r.Given {
					q := Question{Tag: name, Ask: fmt.Sprintf("You live under this in %s: “%s” Think of one time it would have been wrong for you, or for someone you know. What happened?", p.Title, g)}
					if !asked[q.Ask] {
						return q
					}
				}
			}
		}
	}
	start := int(id[0]+id[1]) % len(questions) // not everybody starts at the same one
	order := append(slices.Clone(questions[start:]), questions[:start]...)
	for _, q := range order {
		if !asked[q.Ask] {
			return q
		}
	}
	var held []string
	for _, e := range ledger {
		if e.Hold != "" {
			held = append(held, "“"+e.Hold+"”")
		}
	}
	if len(held) < 2 {
		return Question{Tag: "again", Ask: "What has changed your mind about something lately?"}
	}
	a, b := held[answered%len(held)], held[(answered+1)%len(held)]
	return Question{Tag: "both", Ask: strings.Join([]string{"You have said you hold these:", a, "and", b + ".", "When did one of them get in the way of the other, and which one won?"}, " ")}
}
