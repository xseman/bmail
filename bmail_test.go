package bmail

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// sample is one mail of testdata, see testdata/README.md.
type sample struct {
	path    string // bank/format/case
	bank    bank
	format  string
	message Message
	sealed  *Message // the mail when its movement is in a ZIP, message is then the text inside
	want    json.RawMessage
	broken  string // the error it must end with, instead of want
}

// htmlSample tells the samples that hold HTML from the plain ones.
var htmlSample = regexp.MustCompile(`(?i)<(?:!doctype|html|body|div|table|figure|p)\b`)

func loadSamples(tb testing.TB) []sample {
	tb.Helper()

	var samples []sample

	err := filepath.WalkDir("testdata", func(path string, _ fs.DirEntry, err error) error {
		if err != nil || filepath.Ext(path) != ".json" || strings.Contains(path, "fuzz") {
			return err
		}

		samples = append(samples, loadSample(tb, strings.TrimSuffix(path, ".json")))

		return nil
	})
	if err != nil {
		tb.Fatal(err)
	}

	return samples
}

func loadSample(tb testing.TB, path string) sample {
	tb.Helper()

	name := strings.TrimPrefix(filepath.ToSlash(path), "testdata/")
	parts := strings.Split(name, "/")

	known := slices.IndexFunc(banks, func(b bank) bool { return b.id == parts[0] })
	if known < 0 {
		tb.Fatalf("%s: the bank is not in the table", name)
	}

	description, err := os.ReadFile(path + ".json")
	if err != nil {
		tb.Fatal(err)
	}

	var content struct {
		Error        string          `json:"error"`
		Transactions json.RawMessage `json:"transactions"`
	}

	if err := json.Unmarshal(description, &content); err != nil {
		tb.Fatalf("%s: %v", name, err)
	}

	message, err := Read(strings.NewReader(sampleMail(tb, path, banks[known])))
	if err != nil {
		tb.Fatalf("%s: %v", name, err)
	}

	loaded := sample{
		path:    name,
		bank:    banks[known],
		format:  parts[1],
		message: message,
		want:    content.Transactions,
		broken:  content.Error,
	}

	for _, file := range message.Attachments {
		if strings.HasSuffix(file.Name, ".zip") {
			loaded.sealed = &message
			loaded.message = Message{From: message.From, Text: unzip(tb, file.Data)}
		}
	}

	return loaded
}

// unzip does what a caller does with an encrypted attachment. The samples are
// packed without a password.
func unzip(tb testing.TB, data []byte) string {
	tb.Helper()

	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		tb.Fatal(err)
	}

	var text strings.Builder

	for _, entry := range archive.File {
		file, err := entry.Open()
		if err != nil {
			tb.Fatal(err)
		}

		if _, err := io.Copy(&text, file); err != nil {
			tb.Fatal(err)
		}
	}

	return text.String()
}

// sampleMail returns the whole mail; a sample with the body alone gets the
// headers of a mail from the bank.
func sampleMail(tb testing.TB, path string, b bank) string {
	tb.Helper()

	whole, err := os.ReadFile(path + ".eml")
	if err == nil {
		return string(whole)
	}

	body, err := os.ReadFile(path + ".txt")
	if err != nil {
		tb.Fatal(err)
	}

	kind := "text/plain"
	if htmlSample.Match(body) {
		kind = "text/html"
	}

	return fmt.Sprintf("From: Bank <notice@%s>\r\nContent-Type: %s; charset=utf-8\r\n\r\n%s", b.domains[0], kind, body)
}

func TestSamples(t *testing.T) {
	for _, s := range loadSamples(t) {
		t.Run(s.path, func(t *testing.T) {
			if s.sealed != nil {
				if _, err := Parse(*s.sealed); !errors.Is(err, errEncrypted) {
					t.Errorf("the mail around the attachment: got %v, want %v", err, errEncrypted)
				}
			}

			vouched := s.message
			vouched.From = ""

			for _, message := range []Message{s.message, vouched} {
				notice, err := Parse(message)

				if s.broken != "" {
					if s.broken != "unknown format" || !errors.Is(err, ErrUnknownFormat) {
						t.Fatalf("From %q: got %+v, %v, want the error %q", message.From, notice, err, s.broken)
					}

					continue
				}

				if err != nil {
					t.Fatalf("From %q: %v", message.From, err)
				}

				if notice.Bank != s.bank.id || notice.Format != s.format {
					t.Errorf("From %q: got %s/%s", message.From, notice.Bank, notice.Format)
				}

				got, want := indented(t, notice.Transactions), indented(t, s.want)
				if got != want {
					t.Errorf("From %q: got\n%s\nwant\n%s", message.From, got, want)
				}
			}
		})
	}
}

func TestNoticeSurvivesJSON(t *testing.T) {
	for _, name := range []string{"sk-tatrabanka/bmail/credit", "sk-csob/info24/two-credits-2016"} {
		want, err := Parse(loadSample(t, "testdata/"+name).message)
		if err != nil {
			t.Fatal(err)
		}

		var got Notice
		if err := json.Unmarshal([]byte(indented(t, want)), &got); err != nil {
			t.Fatal(err)
		}

		if indented(t, got) != indented(t, want) || got.Transactions[0].Date.DayOnly != want.Transactions[0].Date.DayOnly {
			t.Errorf("got %+v, want %+v", got, want)
		}
	}
}

// TestCardPaymentIsNoTransfer covers a shop whose reference looks like a field
// of TatraPay, where OK is a credit.
func TestCardPaymentIsNoTransfer(t *testing.T) {
	const line = "AMT=1.00 CURR=978 VS=order SS=1 RES=OK AC=123456 TID=9 TIMESTAMP=26122026120000 HMAC=0a"

	notice, err := Parse(Message{Text: line})
	if err == nil {
		t.Errorf("got %+v, want an error", notice)
	}
}

// TestReferenceIsNoSignature covers a reference that looks like the signature,
// whose place in the line says that the bank has credited the money.
func TestReferenceIsNoSignature(t *testing.T) {
	notice, err := Parse(Message{Text: "AMT=1.00 CURR=978 VS=1 REF=order HMAC=1 RES=OK"})
	if err != nil {
		t.Fatal(err)
	}

	if got := notice.Transactions[0].Status; got != Pending {
		t.Errorf("got %s, want %s", got, Pending)
	}
}

// indented prints JSON with its fields in the order they were written in, so
// the order of the fields is compared too.
func indented(t *testing.T, value any) string {
	t.Helper()

	text, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatal(err)
	}

	return string(text)
}
