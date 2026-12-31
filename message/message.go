// Package message is a saved message: the text and how it looks.
package message

import (
	"encoding/json"
	"strings"
)

// Message is one saved message. The JSON is the same on the Mac and on Android.
type Message struct {
	Text   string   `json:"text"`
	Color  string   `json:"color"`            // a name, "rainbow" or "#RRGGBB"
	Words  []string `json:"words,omitempty"`  // colour per word, "" = Color
	Effect string   `json:"effect,omitempty"` // left, right, up, down, static, …
	Thin   bool     `json:"thin,omitempty"`
}

// Parse reads one saved entry. Older versions saved "colour|text", or just the text.
func Parse(s string) Message {
	var m Message
	if strings.HasPrefix(s, "{") && json.Unmarshal([]byte(s), &m) == nil && m.Text != "" {
		if m.Color == "" {
			m.Color = "white"
		}
		return m
	}
	if c, t, ok := strings.Cut(s, "|"); ok && oldColors[c] {
		return Message{Text: t, Color: c}
	}
	return Message{Text: s, Color: "white"}
}

var oldColors = map[string]bool{"white": true, "red": true, "green": true, "blue": true,
	"yellow": true, "cyan": true, "magenta": true, "rainbow": true}

// String is the entry to save.
func (m Message) String() string {
	b, _ := json.Marshal(m)
	return string(b)
}
