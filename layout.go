package bmail

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// layout describes a notice in the order the bank prints it: a heading that
// opens each movement and labels with values below it. Most formats are one,
// see the grammar in docs/spec.md.
//
// The order is what keeps the text of the other side harmless. Once a payer
// label stands in the text, only the labels listed after it are the bank's. A
// label that the bank prints below the first text of the other side counts once
// in the whole movement: that text could have written it, and a payer label of
// its own that hides the real one.
type layout struct {
	// heading must start with \A and match a movement at the start of a line.
	// It can span lines, a $ needs (?m).
	heading *regexp.Regexp

	// open reads the groups of the heading. It sets the status, and the
	// direction when the amount below has no sign.
	open func(m *movement, head []string) error

	// many says that the bank puts several movements into one mail. Elsewhere a
	// second heading can only be written by the other side.
	many bool

	style  style
	labels []label
}

// style says where a value stands.
type style int

const (
	pairs   style = iota // "label: value"
	stacked              // the value on the next line, "label" or "label:" alone above it
	spaced               // "label value", a table whose cells were joined, or any of those above
)

type label struct {
	// names are the variants of the bank, separated by "|". In a stacked format
	// one with a colon has its value on the same line: any other line like that is
	// text of the other side. An end with a $ is the whole line, since a payer
	// says goodbye too.
	names string
	kind  kind
	set   func(m *movement, value string) error // nil when the model has no field for it
}

type kind int

const (
	value  kind = iota // one line of the bank
	taken              // one line that the heading has read, below a name of the other side
	shared             // one line that repeats in every movement and that a payer does not know
	payer              // text of the other side, up to the next label of the bank
	end                // the start of a line below the last movement, usually of the footer
)

// block is the text of one movement, taken apart but not read.
type block struct {
	head    []string
	values  map[int][]string // the lines of each value, by the index of its label
	current int              // the label whose value goes on, -1 for none
	payer   int              // the last label of the other side, -1 above the first one
	closed  bool             // the label below the text of the other side was read
	ended   bool
	hidden  bool // a heading stands in the text of the other side
}

func (b block) value(i int) string {
	return strings.TrimSpace(strings.Join(b.values[i], "\n"))
}

// read returns the movements of a notice. A text without a heading is broken:
// the mark of the format promised a movement.
func (l layout) read(text string, zone *time.Location) ([]Transaction, error) {
	blocks, err := l.split(text)
	if err != nil {
		return nil, err
	}

	if len(blocks) == 0 {
		return nil, errors.New("no movement found")
	}

	transactions := make([]Transaction, 0, len(blocks))

	belowPayer := false // the other side could have written the block

	for _, b := range blocks {
		if b.hidden && !b.closed {
			return nil, errors.New("a second heading, and nothing says whose it is")
		}

		if belowPayer {
			if err := l.check(b, blocks[0]); err != nil {
				return nil, err
			}
		}

		belowPayer = belowPayer || b.payer >= 0

		m := movement{zone: zone}

		if err := l.fill(&m, b); err != nil {
			return nil, err
		}

		transactions = append(transactions, m.Transaction)
	}

	return transactions, nil
}

// once is read for a bank that prints each of the lines one time: a second one is
// from the other side.
func (l layout) once(lines ...*regexp.Regexp) func(string, *time.Location) ([]Transaction, error) {
	return func(text string, zone *time.Location) ([]Transaction, error) {
		for _, line := range lines {
			if len(line.FindAllString(text, 2)) > 1 {
				return nil, fmt.Errorf("%s: %w", line, errTwice)
			}
		}

		return l.read(text, zone)
	}
}

// split takes the text apart. It knows only which lines are whose.
func (l layout) split(text string) ([]block, error) {
	var (
		blocks []block
		names  = l.names()
		last   = l.last()
	)

	for text != "" {
		head := l.heading.FindStringSubmatch(beginning(text))

		if head != nil && l.opens(blocks) {
			// A long name could push the bank's ending of the sentence out of the
			// beginning and leave the one that it wrote.
			head = l.heading.FindStringSubmatch(text)
		}

		if head != nil && l.opens(blocks) {
			blocks = append(blocks, block{head: head, values: map[int][]string{}, current: -1, payer: -1})
			text = text[len(head[0]):]

			continue
		}

		line, rest, _ := strings.Cut(text, "\n")
		text = rest

		if len(blocks) == 0 {
			continue
		}

		b := &blocks[len(blocks)-1]
		if head != nil && b.ended {
			return nil, errors.New("a heading below the end of the notice")
		}

		b.hidden = b.hidden || head != nil

		if err := l.add(b, names, line); err != nil {
			return nil, err
		}

		_, b.closed = b.values[last]
	}

	return blocks, nil
}

// maxHeading is how many bytes of whole lines a heading can take. A name in it
// can span lines, so a text made of openings would be read to its end from each
// of them.
const maxHeading = 4096

// beginning cuts a text for the search of a heading, after its first line at the
// earliest.
func beginning(text string) string {
	if len(text) <= maxHeading {
		return text
	}

	line, _, _ := strings.Cut(text, "\n")

	return text[:max(len(line), strings.LastIndexByte(text[:maxHeading], '\n'))]
}

// opens says whether a heading below the blocks belongs to the bank.
func (l layout) opens(blocks []block) bool {
	if len(blocks) == 0 {
		return true
	}

	b := blocks[len(blocks)-1]

	return l.many && !b.ended && (b.payer < 0 || b.closed)
}

// add puts one line where it belongs.
func (l layout) add(b *block, names map[string]int, line string) error {
	i, rest, found := l.match(names, line)
	_, seen := b.values[i]
	seen = seen || found && l.labels[i].kind == taken

	switch {
	case found && b.closed && l.labels[i].kind != end:
		return fmt.Errorf("%s: printed below the end of the movement", l.labels[i].name())
	case found && seen && (b.payer < 0 || i >= l.own()):
		return fmt.Errorf("%s: %w", l.labels[i].name(), errTwice)
	case found && i > b.payer:
		b.values[i] = []string{rest}
		b.current = i
		b.ended = l.labels[i].kind == end

		if l.labels[i].kind == payer {
			b.payer = i
		}

	case b.current < 0:
	case l.labels[b.current].kind == payer:
		b.values[b.current] = append(b.values[b.current], line)
	case l.style != pairs && b.value(b.current) == "":
		b.values[b.current] = []string{line}
	}

	return nil
}

// fill reads the values of a block into the movement.
func (l layout) fill(m *movement, b block) error {
	if err := l.open(m, b.head); err != nil {
		return fmt.Errorf("heading: %w", err)
	}

	for i, known := range l.labels {
		text := b.value(i)
		if text == "" || known.set == nil {
			continue
		}

		if err := known.set(m, text); err != nil {
			return fmt.Errorf("%s: %w", known.name(), err)
		}
	}

	return m.finish()
}

// check refuses a block below the text of the other side without the line that
// a payer does not know.
func (l layout) check(b, first block) error {
	for i, known := range l.labels {
		if known.kind == shared && (b.value(i) == "" || b.value(i) != first.value(i)) {
			return fmt.Errorf("%s: a second movement without the one of the first", known.name())
		}
	}

	return nil
}

// last returns the label that the bank prints below the text of the other side
// to close a movement, usually the balance, or -1 when there is none.
func (l layout) last() int {
	last, belowPayer := -1, false

	for i, known := range l.labels {
		switch {
		case known.kind == payer:
			last, belowPayer = -1, true
		case known.kind == value && belowPayer:
			last = i
		}
	}

	return last
}

// own returns how many labels stand above any text of the other side.
func (l layout) own() int {
	for i, known := range l.labels {
		if known.kind == taken {
			return 0
		}

		if known.kind == payer {
			return i
		}
	}

	return len(l.labels)
}

// names maps the folded variants of the labels to their index.
func (l layout) names() map[string]int {
	names := map[string]int{}

	for i, known := range l.labels {
		for name := range strings.SplitSeq(known.names, "|") {
			names[fold(name)] = i
		}
	}

	return names
}

// longestLabel is the most words that a label without a colon can have.
const longestLabel = 8

// match finds the label that a line starts with and the text behind it.
func (l layout) match(names map[string]int, line string) (index int, rest string, found bool) {
	folded := fold(line)

	for name, i := range names {
		if l.labels[i].kind == end && strings.HasPrefix(strings.TrimRight(folded, ",.")+"$", name) {
			return i, "", true
		}
	}

	if i, ok := names[folded]; ok && l.style != pairs {
		return i, "", true
	}

	before, after, colon := strings.Cut(line, ":")
	after = strings.TrimSpace(after)

	if l.style == stacked && after != "" {
		before += ":"
	}

	if i, ok := names[fold(before)]; ok && colon && l.labels[i].kind != end {
		return i, after, true
	}

	if l.style != spaced {
		return -1, "", false
	}

	words := ""
	remaining := line
	index = -1

	for range longestLabel {
		var word string

		word, remaining, _ = strings.Cut(remaining, " ")
		words += word + " "
		remaining = strings.TrimLeft(remaining, " ")

		if i, ok := names[fold(words)]; ok && l.labels[i].kind != end {
			index, rest, found = i, remaining, true
		}
	}

	return index, rest, found
}

func (l label) name() string {
	name, _, _ := strings.Cut(l.names, "|")

	return strings.TrimRight(name, ":$")
}

// fold makes labels comparable: banks print the same one with and without
// diacritics, in any case and with columns aligned by spaces.
func fold(text string) string {
	var folded strings.Builder

	for _, r := range norm.NFD.String(text) {
		if !unicode.Is(unicode.Mn, r) {
			folded.WriteRune(unicode.ToLower(r))
		}
	}

	return strings.Join(strings.Fields(folded.String()), " ")
}
