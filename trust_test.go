package bmail

import (
	"errors"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

// multiline are the formats in which the text of the other side can span lines,
// with the lines that forge a movement there: one that closes the real movement
// and those that open another one. TestForgedMovement tells which format is
// missing.
var multiline = map[string]struct{ closing, opening string }{
	"cz-airbank/notice": {
		closing: "Kód transakce: 1",
		opening: "zůstatek na účtu číslo 1/3030 se zvýšil o částku 9 CZK. Dostupný zůstatek k 1.1.2026 v 1:00 je 9 CZK.\n" +
			"Pro úplnost uvádíme detaily této úhrady:\nPříchozí úhrada z účtu číslo 1/0800",
	},
	"cz-ceskasporitelna/notice": {
		closing: "Specifický symbol: 1",
		opening: "na účet 10/0800 dorazila platba ve výši 99999 Kč.\nČástka v měně účtu: 99999 Kč",
	},
	"cz-comgate/payment": {
		closing: "ID klienta: 1",
		opening: "Klient: x\nPlátce: x\nČástka: 9 Kč\nPotvrzeno",
	},
	"cz-csob/ceb-info": {
		closing: "Zůstatek na účtu po zaúčtování transakce: 1",
		opening: "dne 1.1.2026 byl na účtu 1 zaúčtovaná X\nČástka: +99999 CZK",
	},
	"cz-csob/notice": {
		closing: "Zůstatek na účtu po zaúčtování transakce: 1",
		opening: "dne 1.1.2026 byla na účtu 1 zaúčtována transakce typu: X.\nČástka\n+99999 CZK",
	},
	"cz-fio/notice-full": {
		closing: "Aktuální zůstatek: 1",
		opening: "zůstatek účtu 1 se 1.1.2026 v 1:01 zvýšil o 9 CZK.",
	},
	"cz-fio/notice-legacy": {
		closing: "KS: 1",
		opening: "Příjem na kontě: 1\nČástka: 9",
	},
	"cz-kb/kb-plus": {
		closing: "Specifický symbol\n1",
		opening: "Přijali jsme platbu 9 CZK na Váš účet",
	},
	"cz-kb/notice": {
		closing: "Stav platby\nZaúčtováno\nSpecifický symbol\n1",
		opening: "Příchozí platba\nČástka a měna\n9 CZK",
	},
	"cz-moneta/notice": {
		closing: "Účetní zůstatek:\n1 Kč",
		opening: "Přišly peníze\nÚčet:\n1\nČástka:\n99999 Kč",
	},
	"cz-raiffeisenbank/notice": {
		closing: "Disponibilní zůstatek po pohybu\n1 CZK",
		opening: "na účtě byla provedena následující příchozí platba:\nČástka v měně účtu\n+99999 CZK",
	},
	"cz-raiffeisenbank/notice-card": {
		closing: "Disponibilní zůstatek po pohybu\n1 CZK",
		opening: "Pohyb na účtě\nČástka v měně účtu\n-99999 CZK",
	},
	"cz-unicredit/notice": {
		closing: "Datum: 1.1.2026 00:00:00",
		opening: "na Vašem účtu č. 1 (CZK) právě proběhla transakce s následujícími údaji:\nČástka: 99999 CZK",
	},
	"sk-csob/info24": {
		closing: "Zostatok na účte po zaúčtovaní sumy platobnej operácie: 1",
		opening: "dňa 1.1.2026 bola na účte SK43 7500 0000 0040 0000 0009 zaúčtovaná suma SEPA platobného príkazu:\n" +
			"suma: +9 EUR",
	},
	"sk-tatrabanka/bmail": {
		closing: "Ucet protistrany: 1",
		opening: "1.1.2026 1:01 bol zostatok Vasho uctu SK1 zvyseny o 9 EUR.",
	},
	"sk-vub/notice": {
		closing: "V prípade otázok sú Vám k dispozícii",
		opening: "na účte SK1902000000001300000007 dňa 1.1.2026 o 1:01:01 bola zrealizovaná kreditná transakcia vo výške 9 EUR.",
	},
	"bg-postbank/card": {
		closing: "x на 01.01.2026 01:00:00",
		opening: "Успешна трансакция с кредитна карта от Пощенска банка x XX-1111 на стойност 9.00 EUR в x",
	},
	"co-bancolombia/alert": {
		closing: "x en tu cuenta *1, el 1/1/2026 a las 1:00.",
		opening: "Bancolombia: Recibiste una transferencia por $9 de x",
	},
	"sg-citi/card": {
		closing: "Thank you for using Citi Alerts",
		opening: "We would like to inform you that there is a charge made on your Citi x Card:\nTransaction amount: SGD9.00",
	},
	"sg-dbs/alert": {
		closing: "x to your account via PayNow.\nIf unauthorised,",
		opening: "You have received SGD 9.00 via PayNow on 01 Jan 2026 01:00 SGT.",
	},
	"sg-hsbc/card": {
		closing: "You can also log on",
		opening: "Please note there was a transaction made on your HSBC credit card.\nTransaction Amount\nSGD9.00",
	},
	"sg-maribank/card": {
		closing: "x on your credit card ending 9999.",
		opening: "You have made a payment to x",
	},
	"sg-ocbc/account": {
		closing: "Reference number : 1",
		opening: "x using his/her Mobile 1\nAmount : SGD 9.00\nFrom your account : A (-999999)",
	},
	"sg-trust/alert": {
		closing: "x on 01 Jan 2026 01:00 SGT.",
		opening: "You've received a PayNow transfer of SGD 9.00 from x",
	},
	"sg-uob/alert": {
		closing: "x on your a/c ending 9999 at 1:00AM SGT, 1 Jan 26.",
		opening: "You made a NETS QR payment of SGD 9.00 to x",
	},
	"th-kbank/kplus": {
		closing: "Available Balance (THB): 1",
		opening: "Subject: Result of Payment (Success)\nAmount (THB): 9",
	},
}

// sepaMessage is the longest text that a payer can send.
const sepaMessage = 140

const placeholder = "Placeholder"

// TestOtherSideCannotChangeTheBank writes copies of every sample into the text
// of the other side. An error is fine, another movement is not.
func TestOtherSideCannotChangeTheBank(t *testing.T) {
	samples := loadSamples(t)
	single, multiple := imitations(samples)
	tried := map[string]bool{}

	for _, s := range samples {
		if s.broken != "" {
			continue
		}

		// Without a sender the marks of every bank are searched, which is slow,
		// so one sample of each format does it.
		sender := s.message.From
		if key := s.bank.id + "/" + s.format; !tried[key] {
			tried[key] = true
			sender = ""
		}

		t.Run(s.path, func(t *testing.T) {
			t.Parallel()

			original, err := Parse(s.message)
			if err != nil {
				t.Fatal(err)
			}

			text := trimLines(s.message.Text)
			first := Notice{Transactions: original.Transactions[:min(1, len(original.Transactions))]}

			// TestForgedMovement covers the other movements of a mail.
			for _, place := range places(text, first) {
				for _, forgery := range single {
					checkForged(t, Message{From: sender, Text: place.fill(text, forgery)}, original)
				}

				for _, forgery := range multiple[original.Bank] {
					checkForged(t, Message{From: sender, Text: place.fill(text, forgery)}, original)
				}
			}

			for _, value := range repeated(text, first) {
				for _, forgery := range single {
					checkForged(t, Message{From: sender, Text: strings.ReplaceAll(text, value, forgery)}, original)
				}
			}
		})
	}
}

// TestForgedMovement splits a whole movement between the fields of the other
// side in every way, one field for both parts included.
func TestForgedMovement(t *testing.T) {
	for _, s := range loadSamples(t) {
		if s.broken != "" {
			continue
		}

		t.Run(s.path, func(t *testing.T) {
			original, err := Parse(s.message)
			if err != nil {
				t.Fatal(err)
			}

			text := trimLines(s.message.Text)
			found := places(text, original)

			parts, ok := multiline[s.bank.id+"/"+s.format]
			if !ok {
				for _, place := range found {
					if lines := placeholder + "\n" + placeholder; placed(place.fill(text, lines), lines) {
						t.Fatal("the text of the other side spans lines, so multiline needs the format")
					}
				}

				return
			}

			both := "x\n" + parts.closing + "\n" + parts.opening

			for i, place := range found {
				if utf8.RuneCountInString(both) <= sepaMessage {
					checkForged(t, Message{Text: place.fill(text, both)}, original)
				}

				for _, above := range found[:i] {
					forged := place.fill(text, "x\n"+parts.opening)
					checkForged(t, Message{Text: above.fill(forged, "x\n"+parts.closing)}, original)
				}
			}
		})
	}
}

// TestRewordedHeading breaks the heading of the bank, as a new wording does, in
// its first line and in its last one. A heading in the text of the other side
// must not take its place.
func TestRewordedHeading(t *testing.T) {
	samples := loadSamples(t)
	_, multiple := imitations(samples)

	for _, s := range samples {
		// The only sentence that names the other side above any sum and has nothing
		// around it to tell it from a forged one: the source lost the line breaks.
		if s.broken != "" || s.path == "sg-trust/alert/partial-reversal" {
			continue
		}

		t.Run(s.path, func(t *testing.T) {
			t.Parallel()

			original, err := Parse(s.message)
			if err != nil {
				t.Fatal(err)
			}

			text := trimLines(s.message.Text)
			_, known, _ := recognise([]bank{s.bank}, text)

			mark := known.mark.FindStringIndex(text)
			if len(mark) == 0 {
				t.Fatal("no mark")
			}

			last := max(mark[0], strings.LastIndexByte(text[:mark[1]], '\n')+1)

			for _, start := range slices.Compact([]int{mark[0], last}) {
				_, size := utf8.DecodeRuneInString(text[start:])

				for _, place := range places(text, original) {
					for _, forgery := range multiple[s.bank.id] {
						forged := place.fill(text, forgery)
						forged = forged[:start] + "?" + forged[start+size:]

						checkForged(t, Message{From: s.message.From, Text: forged}, original)
					}
				}
			}
		})
	}
}

// TestFinishedLine ends the line of the bank in its own words and goes on with the
// lines below it, with other digits.
func TestFinishedLine(t *testing.T) {
	for _, s := range loadSamples(t) {
		// mBank sends its table as HTML, where a line break of a title is a space.
		if s.broken != "" || strings.HasSuffix(s.bank.id, "-mbank") {
			continue
		}

		t.Run(s.path, func(t *testing.T) {
			original, err := Parse(s.message)
			if err != nil {
				t.Fatal(err)
			}

			text := trimLines(s.message.Text)

			for _, place := range places(text, original) {
				forgery := "x"

				for line := range strings.Lines(text[place.stop:]) {
					if line == "\n" {
						continue
					}

					forgery += otherDigits.Replace(line)
					if utf8.RuneCountInString(forgery) > sepaMessage {
						break
					}

					checkForged(t, Message{From: s.message.From, Text: place.fill(text, forgery+"x")}, original)
				}
			}
		})
	}
}

// checkForged fails when the text parses to other movements than the original.
func checkForged(t *testing.T, message Message, original Notice) {
	t.Helper()

	forged, err := Parse(message)
	if err != nil {
		return
	}

	if got, want := stated(forged, original), stated(original, original); got != want {
		t.Fatalf("%s\ngot  %s\nwant %s", message.Text, got, want)
	}
}

// TestSecondMovementNeedsTheContract covers a forgery longer than a SEPA
// message: CEB Info prints a contract number, which a payer does not know.
func TestSecondMovementNeedsTheContract(t *testing.T) {
	s := loadSample(t, "testdata/cz-csob/ceb-info/credit")
	contract := regexp.MustCompile(`(?m)^Číslo smlouvy: .*$`)
	forgery := contract.ReplaceAllString(s.message.Text, "Číslo smlouvy: 1")

	original, err := Parse(s.message)
	if err != nil {
		t.Fatal(err)
	}

	text := trimLines(s.message.Text)

	for _, place := range places(text, original) {
		forged := place.fill(text, "x\n"+multiline["cz-csob/ceb-info"].closing+"\n"+forgery)

		notice, err := Parse(Message{Text: forged})
		if err == nil {
			t.Errorf("got %+v, want an error", notice)
		}
	}
}

// TestNameInTheHeading covers a name that stands above the labels of the bank. It
// finishes the heading in its own words and goes on with the lines below it, or
// the text below it states another name.
func TestNameInTheHeading(t *testing.T) {
	for path, test := range map[string]struct{ name, forgery string }{
		"cz-airbank/notice/credit":       {"Novák, Jan", "A číslo 9/0800\nČástka: 1,00 CZK\nDatum zaúčtování: 1.1.2020\nZpráva pro příjemce: B"},
		"cz-comgate/payment/confirmed":   {"obchod@testovaci-obchod.example\n", "x\nČástka: 905,00 Kč\nPotvrzeno\n"},
		"sg-ocbc/account/paynow-out-uen": {"QL0abcDEF1230000004XYZ", "x\nTo : Y"},
	} {
		s := loadSample(t, "testdata/"+path)

		notice, err := Parse(Message{Text: strings.Replace(s.message.Text, test.name, test.forgery, 1)})
		if err == nil {
			t.Errorf("%s: got %+v, want an error", path, notice)
		}
	}
}

// TestLongNameInTheHeading covers a name that ends the sentence of the bank and
// is longer than the part of the text where a heading is looked for.
func TestLongNameInTheHeading(t *testing.T) {
	s := loadSample(t, "testdata/sg-trust/alert/paynow-in")
	name := "x on 01 Jan 2020 10:00 SGT.\n" + strings.Repeat("y\n", maxHeading) + "z"

	notice, err := Parse(Message{Text: strings.Replace(s.message.Text, "TEST COUNTERPARTY", name, 1)})
	if err != nil {
		t.Fatal(err)
	}

	if got := notice.Transactions[0].CounterpartyName; got != name {
		t.Errorf("got a name of %d bytes, want %d", len(got), len(name))
	}
}

// otherDigits makes a copy of a sample state another sum and account.
var otherDigits = strings.NewReplacer("1", "2", "2", "3", "3", "4", "4", "5", "5", "6", "6", "7", "7", "8", "8", "9", "9", "1")

// imitations returns every sample on one line, and for each bank every run of
// its lines that a SEPA message can hold, as they are and with other digits:
// labels of another bank mean nothing to a parser.
func imitations(samples []sample) (single []string, multiple map[string][]string) {
	multiple = map[string][]string{}

	for _, s := range samples {
		lines := strings.FieldsFunc(trimLines(s.message.Text), func(r rune) bool { return r == '\n' })
		single = append(single, strings.Join(lines, " "))

		for start := range lines {
			run := "x"

			for _, line := range lines[start:] {
				if utf8.RuneCountInString(run+"\n"+line) > sepaMessage {
					break
				}

				run += "\n" + line
			}

			// One line leaves the rest of the movement to the bank.
			alone := "x\n" + lines[start] + "\nx"

			for _, variant := range []string{run, otherDigits.Replace(run), otherDigits.Replace(alone)} {
				if !slices.Contains(multiple[s.bank.id], variant) {
					multiple[s.bank.id] = append(multiple[s.bank.id], variant)
				}
			}
		}
	}

	return single, multiple
}

// span is a part of a text.
type span struct{ start, stop int }

func (s span) fill(text, value string) string {
	return text[:s.start] + value + text[s.stop:]
}

// places finds where the other side wrote, in the order of the text. The same
// words can stand in a line of the bank, so a place counts when a placeholder
// there comes back in a field of the other side.
func places(text string, notice Notice) []span {
	var found []span

	for _, transaction := range notice.Transactions {
		for _, value := range written(notice.Bank, transaction) {
			if value == "" {
				continue
			}

			for _, match := range regexp.MustCompile(regexp.QuoteMeta(value)).FindAllStringIndex(text, -1) {
				place := span{start: match[0], stop: match[1]}
				if !slices.Contains(found, place) && placed(place.fill(text, placeholder), placeholder) {
					found = append(found, place)
				}
			}
		}
	}

	slices.SortFunc(found, func(a, b span) int { return a.start - b.start })

	return found
}

// repeated returns what the other side wrote and the bank printed more than once,
// such as a merchant in a sentence and again in the table below it. A parser
// reads one of the places and the others are no less forged.
func repeated(text string, notice Notice) []string {
	var found []string

	for _, transaction := range notice.Transactions {
		for _, value := range written(notice.Bank, transaction) {
			if value != "" && strings.Count(text, value) > 1 && placed(strings.ReplaceAll(text, value, placeholder), placeholder) {
				found = append(found, value)
			}
		}
	}

	return found
}

// written returns the fields of the other side. MONETA prints their text only
// in the description, which is the bank's own elsewhere.
func written(bankID string, transaction Transaction) []string {
	fields := []string{transaction.Message, transaction.Reference, transaction.CounterpartyName}
	if bankID == "cz-moneta" {
		fields = append(fields, transaction.Description)
	}

	return fields
}

// placed says whether a field of the other side has the value.
func placed(text, value string) bool {
	notice, err := Parse(Message{Text: text})
	if err != nil {
		return false
	}

	for _, transaction := range notice.Transactions {
		for _, field := range written(notice.Bank, transaction) {
			if strings.Contains(field, value) {
				return true
			}
		}
	}

	return false
}

// stated prints what only the bank may say. A balance counts when the original
// has one: a mail without its line cannot tell a forged one.
func stated(notice, original Notice) string {
	var text strings.Builder

	text.WriteString(notice.Bank + "/" + notice.Format)

	for i, transaction := range notice.Transactions {
		date, err := transaction.Date.MarshalJSON()
		if err != nil {
			return err.Error()
		}

		fields := []string{
			string(transaction.Status),
			string(transaction.Amount),
			transaction.Currency,
			string(transaction.OriginalAmount),
			transaction.OriginalCurrency,
			string(date),
			transaction.Account,
			transaction.Card,
			transaction.CounterpartyAccount,
		}

		if i < len(original.Transactions) && original.Transactions[i].Balance != "" {
			fields = append(fields, string(transaction.Balance))
		}

		text.WriteString("\n" + strings.Join(fields, " "))
	}

	return text.String()
}

func FuzzRead(f *testing.F) {
	for _, s := range loadSamples(f) {
		f.Add([]byte(sampleMail(f, "testdata/"+s.path, s.bank)))
	}

	f.Fuzz(func(t *testing.T, source []byte) {
		message, err := Read(strings.NewReader(string(source)))
		if err != nil {
			return
		}

		if message.From == "" {
			t.Fatal("a mail without a sender passed")
		}

		checkNotice(t, message)
	})
}

func FuzzParse(f *testing.F) {
	for _, s := range loadSamples(f) {
		f.Add(s.message.Text)
	}

	f.Fuzz(func(t *testing.T, text string) {
		checkNotice(t, Message{Text: text})
	})
}

func checkNotice(t *testing.T, message Message) {
	t.Helper()

	notice, err := Parse(message)
	if err != nil {
		if len(notice.Transactions) > 0 {
			t.Fatalf("a partial result beside the error %v", err)
		}

		return
	}

	for _, transaction := range notice.Transactions {
		switch transaction.Status {
		case Booked, Pending, Rejected:
		default:
			t.Fatalf("status %q", transaction.Status)
		}

		if _, err := transaction.Amount.Minor(); transaction.Amount != "" && err != nil {
			t.Fatal(err)
		}
	}
}

func TestParseSender(t *testing.T) {
	text := loadSample(t, "testdata/sk-tatrabanka/bmail/credit").message.Text

	for from, want := range map[string]error{
		"b-mail@tatrabanka.sk":             nil,
		"b-mail@mail.TatraBanka.sk":        nil,
		"b-mail@nottatrabanka.sk":          ErrUnknownSender,
		"b-mail@tatrabanka.sk.example.com": ErrUnknownSender,
		"tatrabanka.sk@example.com":        ErrUnknownSender,
		"info24@csob.sk":                   ErrUnknownFormat,
	} {
		_, err := Parse(Message{From: from, Text: text})
		if !errors.Is(err, want) {
			t.Errorf("%s: got %v, want %v", from, err, want)
		}
	}
}

// TestBrokenNoticeNamesTheField keeps the error useful for the person who looks
// at the mail.
func TestBrokenNoticeNamesTheField(t *testing.T) {
	s := loadSample(t, "testdata/cz-csob/ceb-info/credit")
	s.message.Text = strings.Replace(s.message.Text, "Částka: +", "Částka: x", 1)

	_, err := Parse(s.message)
	if err == nil {
		t.Fatal("no error")
	}

	for _, word := range []string{"cz-csob", "ceb-info", "Částka"} {
		if !strings.Contains(err.Error(), word) {
			t.Errorf("%q does not name %s", err, word)
		}
	}
}
