package demo

import (
	"context"
	"math"
	"strings"
	"time"

	"github.com/agardenat/heynestor/internal/protocol"
)

type script struct {
	hello, question, busy, answer, confirm, yes, done, refused, failed, typed string
	sources                                                                   []string
}

var scripts = map[string]script{
	"fr": {
		hello:    "Bonjour. Voici ce que je sais faire.",
		question: "Quel temps fera-t-il demain ?",
		busy:     "Le modèle reprend son souffle, j'en ai pour quelques secondes.",
		answer:   "Demain, soleil le matin et quelques nuages l'après-midi, avec vingt et un degrés au plus chaud de la journée.",
		confirm:  "Je peux ajouter un rappel pour prendre des lunettes de soleil. Je l'ajoute ?",
		yes:      "Oui, vas-y.",
		done:     "C'est fait, le rappel est pour huit heures.",
		refused:  "Celle-ci, je ne la fais pas sans ton accord.",
		failed:   "Je n'ai pas pu obtenir de réponse.",
		typed:    "Ceci est une démonstration : aucun modèle n'est branché, mais j'ai bien reçu ta question.",
		sources:  []string{"météo", "agenda"},
	},
	"en": {
		hello:    "Hello. Here is what I can do.",
		question: "What will the weather be like tomorrow?",
		busy:     "The model is catching its breath, this will take a few seconds.",
		answer:   "Tomorrow will be sunny in the morning with a few clouds in the afternoon, and twenty-one degrees at the warmest.",
		confirm:  "I can add a reminder to take your sunglasses. Shall I add it?",
		yes:      "Yes, go ahead.",
		done:     "Done, the reminder is set for eight o'clock.",
		refused:  "I won't do that one without your approval.",
		failed:   "I could not get an answer.",
		typed:    "This is a demo: no model is connected, but I did receive your question.",
		sources:  []string{"weather", "calendar"},
	},
}

func options(lang, value string) protocol.Event {
	s := protocol.Setting{ID: "model", Label: "Modèle", Value: value, Choices: []protocol.Choice{{Value: "fast", Label: "Rapide"}, {Value: "precise", Label: "Précis"}}}
	if lang == "en" {
		s.Label, s.Choices[0].Label, s.Choices[1].Label = "Model", "Fast", "Precise"
	}
	return protocol.Event{Type: protocol.Options, Options: []protocol.Setting{s}}
}

type Demo struct {
	Send     func(protocol.Event)
	Commands <-chan protocol.Command
	Theme    protocol.Theme
	text     script
}

const hop = 40

func levels(text string) []float64 {
	var out []float64
	i := 0
	for _, r := range strings.ToLower(text) {
		v := 0.25
		n := 2
		switch {
		case strings.ContainsRune("aàâoô", r):
			v = 0.95
		case strings.ContainsRune("eéèêiîuûy", r):
			v = 0.6
		case r == ' ':
			v, n = 0.12, 1
		case strings.ContainsRune(".,?!:", r):
			v, n = 0, 7
		case strings.ContainsRune("mbp", r):
			v = 0.05
		}
		for range n {
			out = append(out, v*(0.85+0.15*math.Sin(float64(i)*1.7)))
			i++
		}
	}
	return out
}

func (d *Demo) state(v string) { d.Send(protocol.Event{Type: protocol.State, Value: v}) }
func (d *Demo) say(role, t string) {
	d.Send(protocol.Event{Type: protocol.Message, Role: role, Text: t})
}

func (d *Demo) speak(ctx context.Context, text string) (string, bool) {
	l := levels(text)
	d.say("assistant", text)
	d.state("speaking")
	d.Send(protocol.Event{Type: protocol.Speech, Levels: l, HopMS: hop, InMS: 50, Reset: true})
	return d.wait(ctx, time.Duration(len(l)*hop)*time.Millisecond)
}

func (d *Demo) wait(ctx context.Context, t time.Duration) (string, bool) {
	timer := time.NewTimer(t)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return "", false
		case <-timer.C:
			return "", true
		case c := <-d.Commands:
			switch c.Type {
			case protocol.Ask:
				return c.Text, false
			case protocol.Stop:
				d.Send(protocol.Event{Type: protocol.Speech, Reset: true})
				return "", false
			case protocol.Mic:
				d.Send(protocol.Event{Type: protocol.Mic, Muted: *c.Muted})
			case protocol.Option:
				if v := *c.Value; c.ID == "model" && (v == "fast" || v == "precise") {
					d.Send(options(d.Theme.Language, v))
				}
			}
		}
	}
}

func (d *Demo) Run(ctx context.Context) {
	d.text = scripts[d.Theme.Language]
	d.Send(options(d.Theme.Language, "fast"))
	question := ""
	for ctx.Err() == nil {
		if question != "" {
			question = d.reply(ctx, question)
			continue
		}
		question = d.tour(ctx)
	}
}

func (d *Demo) reply(ctx context.Context, question string) string {
	d.say("user", question)
	d.state("thinking")
	if q, ok := d.wait(ctx, 1500*time.Millisecond); !ok {
		return q
	}
	if q, ok := d.speak(ctx, d.text.typed); !ok {
		return q
	}
	d.state("idle")
	q, _ := d.wait(ctx, 15*time.Second)
	return q
}

func (d *Demo) tour(ctx context.Context) string {
	t := d.text
	next := ""
	step := func(f func(), pause time.Duration) bool {
		f()
		q, ok := d.wait(ctx, pause)
		next = q
		return ok
	}
	speak := func(text string) bool {
		q, ok := d.speak(ctx, text)
		next = q
		return ok
	}
	gesture := func(name string) { d.Send(protocol.Event{Type: protocol.Gesture, Name: name}) }
	ok := step(func() { d.state("idle") }, 2*time.Second)
	gesture("greet")
	ok = ok && speak(t.hello) &&
		step(func() { d.state("hearing") }, 2500*time.Millisecond) &&
		step(func() { d.say("user", t.question); d.state("thinking") }, 1500*time.Millisecond) &&
		step(func() { d.Send(protocol.Event{Type: protocol.Activity, Labels: t.sources}) }, 3*time.Second) &&
		step(func() { d.state("waiting"); d.say("notice", t.busy) }, 4*time.Second) &&
		speak(t.answer) && speak(t.confirm) &&
		step(func() { d.Send(protocol.Event{Type: protocol.State, Value: "asking", ForMS: 5000}) }, 4*time.Second) &&
		step(func() { d.say("user", t.yes); d.state("thinking") }, 1200*time.Millisecond) &&
		step(func() { gesture("nod") }, 600*time.Millisecond) && speak(t.done) &&
		step(func() { d.state("idle") }, 3*time.Second) &&
		step(func() { gesture("shake") }, 600*time.Millisecond) && speak(t.refused) &&
		step(func() { d.state("error"); d.say("notice", t.failed) }, 4*time.Second) &&
		step(func() { d.state("idle") }, 12*time.Second)
	if !ok && next == "" {
		d.state("idle")
		q, _ := d.wait(ctx, 15*time.Second)
		return q
	}
	return next
}
