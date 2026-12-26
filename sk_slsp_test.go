package bmail

import (
	"errors"
	"strings"
	"testing"
)

func TestSLSPEncrypted(t *testing.T) {
	_, err := Parse(Message{Text: "Sifrovana sprava sa nachadza v prilohe. / Encrypted message is attached."})
	if !errors.Is(err, errEncrypted) {
		t.Errorf("got %v, want %v", err, errEncrypted)
	}
}

// TestSLSPOtherMovements: only one credit was seen, so a page with anything else
// must not come back as that credit alone.
func TestSLSPOtherMovements(t *testing.T) {
	text := loadSample(t, "testdata/sk-slsp/notification/credit").message.Text

	for old, changed := range map[string]string{
		"Vklady spolu: 12.00": "Vklady spolu: 24.00",
		"Výbery spolu: 0.00":  "Výbery spolu: 5.00",
		"vklad  ":             "výber  ",
	} {
		notice, err := Parse(Message{Text: strings.Replace(text, old, changed, 1)})
		if err == nil {
			t.Errorf("%s: got %+v, want an error", changed, notice)
		}
	}
}
