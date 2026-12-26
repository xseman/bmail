package bmail

import (
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/mail"
	"net/textproto"
	"regexp"
	"strings"
	"time"
	"unicode"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
	"golang.org/x/net/html/charset"
)

// Message is a mail reduced to what a notice is read from. Read makes it from a
// whole mail; a caller who decrypted an attachment makes it from the text.
type Message struct {
	From        string    // the bare address; empty when the caller vouches for Text
	Subject     string    // decoded
	Date        time.Time // zero when the header is missing or unreadable
	Text        string    // the text and HTML parts, one line of the mail per line
	Attachments []Attachment
}

// Attachment is a part of the mail that is no text, such as an encrypted ZIP or
// a PGP message. The caller decrypts it.
type Attachment struct {
	Name string
	Type string
	Data []byte
}

// maxDepth is how deep MIME parts may nest. mBank needs three levels, a mail
// with thousands of them is made to exhaust the reader.
const maxDepth = 10

// htmlSpace is white space in HTML, where U+00A0 is not.
var htmlSpace = regexp.MustCompile(`[ \t\r\n\f]+`)

var words = mime.WordDecoder{CharsetReader: charset.NewReaderLabel}

// Read reads a whole mail as defined by RFC 5322. It fails when the mail does
// not have one From with one address, since an empty From means to Parse that
// the caller vouches for the text.
func Read(r io.Reader) (Message, error) {
	source, err := mail.ReadMessage(r)
	if err != nil {
		return Message{}, fmt.Errorf("read mail: %w", err)
	}

	from, err := sender(source.Header)
	if err != nil {
		return Message{}, fmt.Errorf("read mail: %w", err)
	}

	content, err := readPart(textproto.MIMEHeader(source.Header), source.Body, 0)
	if err != nil {
		return Message{}, fmt.Errorf("read mail: %w", err)
	}

	// The date is only offered to the caller, a mail without it can be parsed.
	date, err := source.Header.Date()
	if err != nil {
		date = time.Time{}
	}

	return Message{
		From:        from,
		Subject:     decodeWords(source.Header.Get("Subject")),
		Date:        date,
		Text:        normalize(content.text),
		Attachments: content.attachments,
	}, nil
}

// sender returns the only address of the only From. A second one could be the
// one that a mail server checked. "From :" is read as From, as some servers do.
func sender(header mail.Header) (string, error) {
	var values []string

	for name, lines := range header {
		if strings.EqualFold(strings.TrimSpace(name), "From") {
			values = append(values, lines...)
		}
	}

	if len(values) != 1 {
		return "", fmt.Errorf("%d From headers instead of one", len(values))
	}

	parser := mail.AddressParser{WordDecoder: &words}

	addresses, err := parser.ParseList(values[0])
	if err != nil {
		return "", fmt.Errorf("the From header: %w", err)
	}

	if len(addresses) != 1 {
		return "", fmt.Errorf("%d addresses in From instead of one", len(addresses))
	}

	return addresses[0].Address, nil
}

// content is what a MIME part and the parts inside it hold.
type content struct {
	plain       bool // the text comes from a text/plain part
	text        string
	attachments []Attachment
}

func readPart(header textproto.MIMEHeader, body io.Reader, depth int) (content, error) {
	// DKIM signs the last header of a name and Get returns the first one, which
	// anyone can add to a genuine mail.
	for _, name := range []string{"Content-Type", "Content-Transfer-Encoding"} {
		if len(header.Values(name)) > 1 {
			return content{}, fmt.Errorf("more than one %s", name)
		}
	}

	kind, params := "text/plain", map[string]string{}

	if value := header.Get("Content-Type"); value != "" {
		var err error

		kind, params, err = mime.ParseMediaType(value)
		if err != nil && !errors.Is(err, mime.ErrInvalidMediaParameter) {
			return content{}, fmt.Errorf("content type %q: %w", value, err)
		}
	}

	if strings.HasPrefix(kind, "multipart/") {
		return readParts(kind, multipart.NewReader(body, params["boundary"]), depth+1)
	}

	data, err := decodeTransfer(header.Get("Content-Transfer-Encoding"), body)
	if err != nil {
		return content{}, fmt.Errorf("a %s part: %w", kind, err)
	}

	switch kind {
	case "text/plain":
		text, err := decodeCharset(params["charset"], data)
		return content{plain: true, text: text}, err

	case "text/html":
		text, err := htmlText(data, params["charset"])
		return content{text: text}, err

	default:
		file := Attachment{Name: fileName(header, params), Type: kind, Data: data}
		return content{attachments: []Attachment{file}}, nil
	}
}

func readParts(kind string, parts *multipart.Reader, depth int) (content, error) {
	if depth > maxDepth {
		return content{}, fmt.Errorf("parts nested deeper than %d", maxDepth)
	}

	var (
		whole content
		texts []content
	)

	for {
		part, err := parts.NextRawPart()
		if errors.Is(err, io.EOF) {
			break
		}

		if err != nil {
			return content{}, fmt.Errorf("a %s part: %w", kind, err)
		}

		inner, err := readPart(part.Header, part, depth)
		if err != nil {
			return content{}, err
		}

		whole.attachments = append(whole.attachments, inner.attachments...)

		if strings.TrimSpace(inner.text) != "" {
			texts = append(texts, inner)
		}
	}

	// The alternatives repeat one text, reading two would count a movement twice.
	if kind == "multipart/alternative" && len(texts) > 0 {
		texts = []content{preferPlain(texts)}
	}

	var text strings.Builder

	for _, inner := range texts {
		text.WriteString(inner.text + "\n")
	}

	whole.text = text.String()

	return whole, nil
}

func preferPlain(texts []content) content {
	for _, inner := range texts {
		if inner.plain {
			return inner
		}
	}

	return texts[0]
}

func decodeTransfer(encoding string, body io.Reader) ([]byte, error) {
	switch strings.ToLower(strings.TrimSpace(encoding)) {
	case "", "7bit", "8bit", "binary":
	case "quoted-printable":
		body = quotedprintable.NewReader(body)
	case "base64":
		body = base64.NewDecoder(base64.StdEncoding, body)
	default:
		return nil, fmt.Errorf("unknown transfer encoding %q", encoding)
	}

	return io.ReadAll(body)
}

func decodeCharset(name string, data []byte) (string, error) {
	if name == "" {
		return string(data), nil
	}

	encoding, _ := charset.Lookup(name)
	if encoding == nil {
		return "", fmt.Errorf("unknown charset %q", name)
	}

	text, err := encoding.NewDecoder().Bytes(data)

	return string(text), err
}

func decodeWords(value string) string {
	decoded, err := words.DecodeHeader(value)
	if err != nil {
		return value // nothing is read from it, so the raw header is good enough
	}

	return decoded
}

func fileName(header textproto.MIMEHeader, params map[string]string) string {
	_, disposition, err := mime.ParseMediaType(header.Get("Content-Disposition"))
	if err == nil && disposition["filename"] != "" {
		return decodeWords(disposition["filename"])
	}

	return decodeWords(params["name"])
}

// htmlText turns HTML into the lines a person sees. It walks the tokens instead
// of a tree, so nested tags cannot exhaust the stack.
func htmlText(data []byte, declared string) (string, error) {
	if declared == "" {
		_, declared, _ = charset.DetermineEncoding(data, "text/html") // reads the meta tag
	}

	source, err := decodeCharset(declared, data)
	if err != nil {
		return "", err
	}

	// DBS declares some of its plain text as HTML, where its lines would run
	// together.
	if !strings.Contains(source, "<") {
		return source, nil
	}

	// A bank can sign its mail without Content-Type, so anyone can resend a
	// genuine plain one as HTML, where a <br> of the payer would start a line.
	if !strings.HasPrefix(strings.TrimLeft(source, "\ufeff \t\r\n"), "<") {
		return "", errors.New("the text does not start with a tag")
	}

	var (
		text   strings.Builder
		spaced bool      // the text ends with white space, more of it is not shown
		hidden atom.Atom // the element whose content is not shown
		tokens = html.NewTokenizer(strings.NewReader(source))
	)

	for {
		kind := tokens.Next()

		switch kind {
		case html.ErrorToken:
			if errors.Is(tokens.Err(), io.EOF) {
				return text.String(), nil
			}

			return "", tokens.Err()

		case html.TextToken:
			if hidden != 0 {
				continue
			}

			value := htmlSpace.ReplaceAllString(string(tokens.Text()), " ")
			if spaced {
				value = strings.TrimPrefix(value, " ")
			}

			if value != "" {
				text.WriteString(value)
				spaced = strings.HasSuffix(value, " ")
			}

		case html.StartTagToken, html.SelfClosingTagToken, html.EndTagToken:
			name, _ := tokens.TagName()
			tag := atom.Lookup(name)

			switch {
			case kind == html.EndTagToken && tag == hidden, tag == atom.Body:
				hidden = 0 // a body ends a head that was left open
			case kind != html.EndTagToken && hidden == 0 && isHidden(tag):
				hidden = tag
			}

			if endsLine(tag) {
				text.WriteByte('\n')

				spaced = true
			}

		default: // comments hold rows the bank left out, ČSOB has them with values
		}
	}
}

func isHidden(tag atom.Atom) bool {
	return tag == atom.Head || tag == atom.Style || tag == atom.Script
}

func endsLine(tag atom.Atom) bool {
	switch tag {
	case atom.Address, atom.Article, atom.Aside, atom.Blockquote, atom.Body, atom.Br, atom.Caption, atom.Center,
		atom.Dd, atom.Div, atom.Dl, atom.Dt, atom.Figcaption, atom.Figure, atom.Footer, atom.Form,
		atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6, atom.Header, atom.Hr, atom.Li, atom.Main, atom.Nav,
		atom.Ol, atom.P, atom.Pre, atom.Section, atom.Table, atom.Tbody, atom.Td, atom.Tfoot, atom.Th, atom.Thead,
		atom.Tr, atom.Ul:
		return true
	default:
		return false
	}
}

// normalize leaves one kind of line end and one kind of space. A bank ends its
// lines with a line feed or a tag, so U+2028 and the like come from the other side
// and start none.
func normalize(text string) string {
	clean := func(r rune) rune {
		switch {
		case r == '\n':
			return r
		case unicode.IsSpace(r):
			return ' '
		case unicode.Is(unicode.Cf, r): // zero-width characters and U+FEFF
			return -1
		default:
			return r
		}
	}

	return strings.Map(clean, strings.ReplaceAll(text, "\r\n", "\n"))
}

func trimLines(text string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSpace(line)
	}

	return strings.Join(lines, "\n")
}
