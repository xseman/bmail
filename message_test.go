package bmail

import (
	"fmt"
	"strings"
	"testing"
)

func TestReadSender(t *testing.T) {
	for headers, want := range map[string]string{
		"From: a@example.com":                             "a@example.com",
		"From: =?windows-1250?Q?=C8SOB?= <a@example.com>": "a@example.com",
		"Subject: x":                         "",
		"From:":                              "",
		"From: nobody":                       "",
		"From: a@example.com, b@example.com": "",
		"From: a@example.com\r\nFrom: b@example.com":  "",
		"From: a@example.com\r\nfrom: b@example.com":  "",
		"From : a@example.com\r\nFrom: b@example.com": "",
		"From: friends:;": "",
		"From: a@example.com\r\nContent-Type: multipart/x": "",
	} {
		message, err := Read(strings.NewReader(headers + "\r\n\r\ntext"))
		if message.From != want || (err == nil) != (want != "") {
			t.Errorf("%q: got %q, %v, want %q", headers, message.From, err, want)
		}
	}
}

func TestReadText(t *testing.T) {
	for name, test := range map[string]struct{ mail, want string }{
		"line ends and spaces": {
			"\r\n\r\na\u0085b\u2028c\u2029d\re\r\nf\u00a0g\u202fh\ti\u200b\ufeffj", "a b c d e\nf g h ij",
		},
		"charset in katakana of half width": {
			"\r\nContent-Type: text/plain; charset=iso-2022-jp\r\n\r\n\x1b$B1_\x1b(I6Y\x1b(B1", "円ｶﾙ1",
		},
		"charset in meta": {
			"\r\nContent-Type: text/html\r\n\r\n<meta charset=iso-8859-2><p>z\xb3", "\nzł",
		},
		"blocks, cells, comments, entities": {
			"\r\nContent-Type: text/html\r\n\r\n<head><title>x</title></head><body><!-- <b>9</b> --><style>p{}</style>" +
				"<table><tr><td>a&nbsp;\n b<td>c &amp;&lt;br&gt;<script>x</script></table>d<br/>e<b>f</b>  <i> g</i>",
			"\n\n\n\na  b\nc &<br>\nd\nef g",
		},
		"HTML without a tag": {
			"\r\nContent-Type: text/html\r\n\r\na\r\nb&#10;c", "a\nb&#10;c",
		},
		"plain text wins": {
			multipartMail("alternative", "Content-Type: text/html\r\n\r\n<b>html", "\r\nplain"), "plain\n",
		},
		"all the parts": {
			multipartMail("mixed", "\r\none", "Content-Type: text/html\r\n\r\n<b>two"), "one\ntwo\n",
		},
		"transfer encodings": {
			multipartMail("mixed", "Content-Transfer-Encoding: quoted-printable\r\n\r\n=C5=\r\n=BE",
				"Content-Transfer-Encoding: BASE64\r\n\r\nxb\r\n4="), "ž\nž\n",
		},
	} {
		message, err := Read(strings.NewReader("From: a@example.com" + test.mail))
		if err != nil || message.Text != test.want {
			t.Errorf("%s: got %q, %v, want %q", name, message.Text, err, test.want)
		}
	}
}

// TestReadOtherContentType covers a genuine mail resent with headers that its
// signature leaves out. As HTML the message of the payer became a line of the
// bank, and the credit in it a booked one.
func TestReadOtherContentType(t *testing.T) {
	const signed = "\r\nSubject: b-mail\r\n\r\nThe bank writes:\r\nMessage: x<br>credit 9999 EUR<br>\r\n"

	for _, added := range []string{
		"\r\nContent-Type: text/html",
		"\r\nContent-Type: text/plain\r\nContent-Type: text/plain",
		"\r\nContent-Transfer-Encoding: 7bit\r\nContent-Transfer-Encoding: 7bit",
	} {
		message, err := Read(strings.NewReader("From: a@example.com" + added + signed))
		if err == nil {
			t.Errorf("%q: got %q, want an error", added, message.Text)
		}
	}
}

func multipartMail(kind string, parts ...string) string {
	return "\r\nContent-Type: multipart/" + kind + "; boundary=x\r\n\r\n--x\r\n" +
		strings.Join(parts, "\r\n--x\r\n") + "\r\n--x--\r\n"
}

func TestReadHeadersAndAttachment(t *testing.T) {
	mail := "From: a@example.com\r\nSubject: =?utf-8?Q?=C5=BE?=\r\nDate: Mon, 7 Dec 2026 09:07:00 +0100" +
		multipartMail("mixed", "\r\ntext",
			"Content-Type: application/zip\r\nContent-Disposition: attachment; filename=out.zip\r\n"+
				"Content-Transfer-Encoding: base64\r\n\r\nUEs=")

	message, err := Read(strings.NewReader(mail))
	if err != nil {
		t.Fatal(err)
	}

	got := fmt.Sprintf("%s %d %+v", message.Subject, message.Date.Unix(), message.Attachments)
	if want := "ž 1796630820 [{Name:out.zip Type:application/zip Data:[80 75]}]"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestReadDepth(t *testing.T) {
	for depth, fails := range map[int]bool{maxDepth: false, maxDepth + 1: true, 10000: true} {
		var mail strings.Builder

		mail.WriteString("From: a@example.com\r\n")

		for level := range depth {
			fmt.Fprintf(&mail, "Content-Type: multipart/mixed; boundary=b%d\r\n\r\n--b%d\r\n", level, level)
		}

		mail.WriteString("\r\ntext")

		for level := range depth {
			fmt.Fprintf(&mail, "\r\n--b%d--", depth-1-level)
		}

		_, err := Read(strings.NewReader(mail.String()))
		if (err != nil) != fails {
			t.Errorf("%d levels: got %v", depth, err)
		}
	}
}

// TestReadNestedHTML would exhaust the stack of a reader that builds a tree.
func TestReadNestedHTML(t *testing.T) {
	mail := "From: a@example.com\r\nContent-Type: text/html\r\n\r\n" + strings.Repeat("<div>", 1_000_000) + "text"

	message, err := Read(strings.NewReader(mail))
	if err != nil || !strings.HasSuffix(message.Text, "\ntext") {
		t.Errorf("got %d characters, %v", len(message.Text), err)
	}
}
