package message

import (
	"reflect"
	"testing"
)

func TestOldAndNewEntries(t *testing.T) {
	for in, want := range map[string]Message{
		"red|HI":      {Text: "HI", Color: "red"},
		"HELLO":       {Text: "HELLO", Color: "white"},
		"A|B":         {Text: "A|B", Color: "white"},
		"{not json":   {Text: "{not json", Color: "white"},
		"white|a|b 😀": {Text: "a|b 😀", Color: "white"},
	} {
		if got := Parse(in); !reflect.DeepEqual(got, want) {
			t.Errorf("%q: %+v", in, got)
		}
	}
	m := Message{Text: "HI YOU", Color: "#ff8800", Words: []string{"", "red"}, Effect: "right", Thin: true}
	if got := Parse(m.String()); !reflect.DeepEqual(got, m) {
		t.Errorf("round trip %+v", got)
	}
}
