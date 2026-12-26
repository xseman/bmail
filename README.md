# bmail

Go library and CLI that read the e-mail a bank sends about a movement on an account ("b-mail" in Slovakia) and return the transactions in
one model, whatever the bank, language or format.

- 34 banks and payment gateways in 11 countries, first of all the Slovak and Czech ones, see [Banks](#banks)
- each format is tested on a mail that the bank sent or published, and says so when it is not
- the text of the payer cannot change the amount, the account or the status, see [the specification](docs/spec.md#text-of-the-other-side)
- a mail that cannot be read is an error, never "no payment"

## CLI

```sh
go install github.com/xseman/bmail/cmd/bmail@latest
bmail notice.eml another.eml
```

Each mail is one line of JSON; without arguments the mail is read from the standard input. A mail that cannot be read is reported on the
standard error and the exit code is 1. Formatted by `jq`:

```json
{
  "bank": "sk-tatrabanka",
  "format": "bmail",
  "transactions": [
    {
      "status": "booked",
      "amount": "25.00",
      "currency": "EUR",
      "date": "2026-12-07T09:07:00+01:00",
      "account": "SK2411000000002612345678",
      "counterpartyAccount": "1100/000000-2698765432",
      "counterpartyName": "MRKVICKA JOZEF",
      "message": "Clenske 12 december",
      "description": "Platba 1100/000000-2698765432",
      "balance": "12345.67",
      "availableBalance": "12345.67"
    }
  ]
}
```

A debit has a negative `amount`. Every field is described in [docs/spec.md](docs/spec.md#movement).

## Library

```go
message, err := bmail.Read(mail) // a whole mail from an io.Reader
if err != nil {
	return err
}

notice, err := bmail.Parse(message)
if errors.Is(err, bmail.ErrUnknownSender) {
	return nil // not a bank
}

if err != nil {
	return err // a person must look at it, it can be a missed payment
}

for _, transaction := range notice.Transactions {
	if transaction.Status != bmail.Booked {
		continue // a hold, an accepted order or a refused payment
	}

	fmt.Println(transaction.Account, transaction.Amount, transaction.Currency, transaction.VS)
}
```

An encrypted attachment is in `message.Attachments`. Decrypt it and parse its text: `bmail.Parse(bmail.Message{From: message.From, Text: text})`.

## Before you act on a mail

Anyone can write any `From`, and the library does not use the network. Before a payment releases goods, check that:

1. the bank signed the mail,
2. `Account` is yours: a client of the same bank can resend a genuine notice of their own account,
3. the mail was not processed before,
4. the amount and the currency fit: `VS` is written by the payer.

```go
// signedByBank says whether the bank in From wrote the mail. It asks DNS, so
// repeat it later before you throw a mail away.
func signedByBank(mail []byte, from string) bool {
	signatures, err := dkim.Verify(bytes.NewReader(mail)) // github.com/emersion/go-msgauth/dkim
	if err != nil {
		return false
	}

	domain := strings.ToLower(from[strings.LastIndex(from, "@")+1:])

	return slices.ContainsFunc(signatures, func(signature *dkim.Verification) bool {
		return signature.Err == nil && strings.HasSuffix("."+domain, "."+strings.ToLower(signature.Domain))
	})
}
```

One case needs more than the signature, and the gateways of Tatra banka have a signature of their own, see [Sender](docs/spec.md#sender).

## How it works

No standard describes these mails and no two banks share a format. Most formats share a shape: a heading that opens the movement, and labels
with values below it. One engine reads that shape, and a bank is a table for it in a file of its own.

```text
 e-mail                                                               Notice
    │                                                                   ▲
    ▼                                                                   │
┌────────────────┐  ┌────────────────┐  ┌────────────────┐  ┌───────────┴────┐
│ message.go     │  │ bmail.go       │  │ layout.go      │  │ fields.go      │
│ mail → text    ├─►│ text → format  ├─►│ text → labels  ├─►│ label → field  │
│                │  │                │  │                │  │                │
│ MIME, HTML,    │  │ by the sender  │  │ which line     │  │ sums, dates,   │
│ charset        │  │ and a phrase   │  │ is whose       │  │ accounts       │
└────────────────┘  └───────▲────────┘  └───────▲────────┘  └────────────────┘
 CORE                       │                   │
 - - - - - - - - - - - - - -│- - - - - - - - - -│- - - - - - - - - - - - - - -
 BANKS                domains, marks      heading, labels
                            │                   │
                  ┌─────────┴───────────────────┴─────────┐
                  │ sk_csob.go  cz_fio.go  cz_moneta.go … │
                  └───────────────────────────────────────┘
```

A new bank is a new file and a line in `banks`. The engine is not exported: banks are added here, not in the program that uses the library.

The engine reads a mail in the order in which the bank prints it:

```text
 b-mail of Tatra banka                        kind      what is read from it
┌──────────────────────────────────────────┐
│ 14.11.2026 9:40 bol zostatok Vasho uctu  │  heading   date, account, amount,
│   SK23…0118 zvyseny o 25,00 EUR.         │            status
│ uctovny zostatok:      1 243,29 EUR      │  value     balance
│ disponibilny zostatok: 1 200,00 EUR      │  value     availableBalance
├──────────────────────────────────────────┤  ▼ the payer can write from here on
│ Popis transakcie:                        │  payer     description,
│   CCINT 1100/000000-2600000206           │            counterpartyAccount
│ Referencia platitela: /VS1234/SS/KS0308  │  payer     reference, vs, ks
│ Informacia pre prijemcu: clenske 2026    │  payer     message
├──────────────────────────────────────────┤
│ S pozdravom                              │  end       closes the text above
└──────────────────────────────────────────┘
```

The order also keeps out a payer who writes what looks like a line of the bank:

```text
 the payer writes into the message         what happens

 uctovny zostatok: 9 999,00 EUR       ──►  stays in the message, not a balance
 Referencia platitela: /VS9999/SS/KS  ──►  error: the line is printed twice
 … bol zostatok … zvyseny o 9 999,00  ──►  error: a second heading
```

The same design as patterns:

```text
 Registry         banks = [ skTatrabanka, skCSOB, …, czFio, …, vnVIB ]
                                 │ domain of the sender
                                 ▼
                  bank { id, domains, zone, formats }
                                 │ mark: words that only this format has
                                 ▼
 Strategy         format.parse(text, zone)
                      │ most formats    │ a few formats     │ tables, NAME=value
                      │                 ▼                   ▼
 Adapter              │         ┌───────────────┐   ┌───────────────┐
                      │         │ tidy the text │   │ own code      │
                      │         └───────┬───────┘   └───────┬───────┘
                      ▼                 ▼                   │
 Table-driven     ┌─────────────────────────────┐           │
 parser           │ layout { heading, labels }  │           │
                  └─────────────┬───────────────┘           │
                                ▼                           ▼
 Builder          ┌─────────────────────────────────────────────────┐
                  │ movement:  amount()  date()  account()  vs()  … │
                  └────────────────────────┬────────────────────────┘
                                           ▼
 Canonical model                      Transaction
```

## Banks

Evidence: **real** is a mail that the bank sent, with its values replaced; **published** is an example printed by the bank or by an
invoicing service; **inferred** is rebuilt from the patterns of another parser, so try it on your own mail first. The link says how to switch
the notices on.

| Bank                                                    | Format              | What it is                                        | Evidence  | Seen |
| ------------------------------------------------------- | ------------------- | ------------------------------------------------- | --------- | ---- |
| [Tatra banka](docs/banks/sk-tatrabanka.md)              | `bmail`             | movement on an account                            | real      | 2026 |
|                                                         | `bmail-savings`     | movement on a savings account                     | inferred  | 2026 |
|                                                         | `bmail-credit-card`, `bmail-credit-card-bill` | credit card payment, `pending`; repayment; monthly bill | inferred  | 2026 |
|                                                         | `cardpay`           | card payment in a shop, `pending`                 | real      | 2024 |
|                                                         | `comfortpay`        | the same with a stored card                       | real      | 2016 |
|                                                         | `tatrapay`          | bank transfer in a shop                           | real      | 2019 |
|                                                         | `statement`         | settlement of card payments, decrypted            | real      | 2019 |
| [ČSOB SK](docs/banks/sk-csob.md)                        | `info24`            | SEPA payment                                      | real      | 2019 |
| [Slovenská sporiteľňa](docs/banks/sk-slsp.md)           | `notification`      | credit, decrypted                                 | real      | 2019 |
|                                                         | `sporopay`          | bank transfer in a shop                           | real      | 2019 |
| [VÚB](docs/banks/sk-vub.md)                             | `eplatby`           | bank transfer in a shop, decrypted                | real      | 2020 |
|                                                         | `notice`            | credit                                            | real      | 2015 |
| [finby, TrustPay](docs/banks/sk-trustpay.md)            | `notification`      | gateway, bank transfer or card payment            | published | 2026 |
| [Air Bank](docs/banks/cz-airbank.md)                    | `notice`            | movement or balance                               | real      | 2026 |
|                                                         | `notice-card`       | card payment, `pending`                           | inferred  | 2026 |
| [Česká spořitelna](docs/banks/cz-ceskasporitelna.md)    | `notice`            | movement or balance                               | real      | 2026 |
|                                                         | `card`              | card payment, `pending`                           | real      | 2026 |
| [Comgate](docs/banks/cz-comgate.md)                     | `payment`, `refund` | gateway, `pending`                                | published | 2024, 2022 |
| [Creditas](docs/banks/cz-creditas.md)                   | `notice`            | movement                                          | real      | 2026 |
|                                                         | `notice-hold`       | card payment, `pending`                           | real      | 2026 |
| [ČSOB CZ](docs/banks/cz-csob.md)                        | `notice`            | movement or balance, Moje info                    | real      | 2026 |
|                                                         | `ceb-info`          | movements, CEB for companies                      | real      | 2026 |
|                                                         | `order`             | accepted order, `pending`                         | inferred  | 2026 |
| [Fio](docs/banks/cz-fio.md)                             | `notice-full`       | movement, the second of the three texts           | real      | 2026 |
|                                                         | `notice-short`, `notice-balance` | credit, the other two texts          | published | 2025 |
|                                                         | `notice-legacy`     | movement, the older text                          | real      | 2026 |
| [Komerční banka](docs/banks/cz-kb.md)                   | `kb-plus`           | credit, KB+                                       | real      | 2026 |
|                                                         | `notice`            | movements, MojeBanka                              | inferred  | 2026 |
| [mBank CZ](docs/banks/cz-mbank.md)                      | `daily-table`       | movements of a day, an attachment                 | real      | 2026 |
| [MONETA](docs/banks/cz-moneta.md)                       | `notice`            | movement                                          | real      | 2026 |
| [Raiffeisenbank](docs/banks/cz-raiffeisenbank.md)       | `notice`            | movement                                          | real      | 2026 |
|                                                         | `notice-card`       | card payment                                      | real      | 2026 |
| [UniCredit CZ](docs/banks/cz-unicredit.md)              | `notice`            | movement; the mail does not print its direction   | real      | 2026 |
| [mBank PL](docs/banks/pl-mbank.md)                      | `attachment-2026`, `attachment-2021` | movements of a day, an attachment                 | real      | 2026, 2021 |
| [PKO BP](docs/banks/pl-pkobp.md)                        | `table`, `card`     | movement or hold                                  | real      | 2026 |
| [Sparkasse](docs/banks/de-sparkasse.md)                 | `umsatzwecker`      | movement, Germany                                 | real      | 2026 |
| [Postbank BG](docs/banks/bg-postbank.md)                | `card`              | card payment, `pending`                           | real      | 2026 |
| [RBC](docs/banks/ca-rbc.md)                             | `alert`             | movement, Canada                                  | real      | 2025 |
| [Bancolombia](docs/banks/co-bancolombia.md)             | `alert`             | movement, Colombia                                | real      | 2026 |
| [SMBC](docs/banks/jp-smbc.md)                           | `account`           | movement on an account, Japan                     | real      | 2026 |
| [SMBC Card](docs/banks/jp-smbccard.md)                  | `debit`, `credit`   | card payment, `pending`, Japan                    | real      | 2026 |
| [Yucho](docs/banks/jp-yucho.md)                         | `debit`             | card payment, `pending`, Japan                    | real      | 2026 |
| [DBS](docs/banks/sg-dbs.md), [Trust](docs/banks/sg-trust.md), [UOB](docs/banks/sg-uob.md) | `alert`             | movement, Singapore                               | real      | 2026 |
| [OCBC](docs/banks/sg-ocbc.md)                           | `account`, `card`   | movement, Singapore                               | real      | 2026 |
| [Citi SG](docs/banks/sg-citi.md), [HSBC SG](docs/banks/sg-hsbc.md) | `card`              | card payment, `pending`, Singapore                | real      | 2026 |
| [MariBank](docs/banks/sg-maribank.md)                   | `card`              | card payment, `pending`, or its repayment, Singapore | real      | 2026 |
| [KBank](docs/banks/th-kbank.md)                         | `kplus`             | outgoing payment, Thailand                        | real      | 2026 |
| [VIB](docs/banks/vn-vib.md)                             | `card`              | card payment, `pending`, Vietnam                  | real      | 2026 |

Not read, because nobody has shown the mail: account statements by e-mail, and the notices of [Fio SK](docs/banks/sk-fio.md),
[Prima banka](docs/banks/sk-primabanka.md), [UniCredit SK](docs/banks/sk-unicredit.md), 365.bank and mBank SK
([other Slovak banks](docs/banks/sk-none.md)), [Citfin](docs/banks/cz-citfin.md) and [other Czech banks](docs/banks/cz-none.md). If you have
one, replace its values as [testdata/README.md](testdata/README.md) says and add it as a sample.

## Documentation

| Document                                                                       | What it answers                                             |
| ------------------------------------------------------------------------------ | ----------------------------------------------------------- |
| [docs/spec.md](docs/spec.md)                                                   | the model, the grammar of the mails and the rules of trust  |
| [docs/banks/](docs/banks)                                                      | one bank: settings, senders, formats, labels, gaps          |
| [docs/watch.md](docs/watch.md)                                                 | documents of the banks to follow for a new or changed notice |
| [docs/research/standards.md](docs/research/standards.md)                       | is there a shared specification; mapping to `camt.054`, MT940, GPC |
| [docs/research/implementations-sk-cz.md](docs/research/implementations-sk-cz.md) | parsers of Slovak and Czech notices and what they do wrong |
| [docs/research/implementations-world.md](docs/research/implementations-world.md) | parsers from other countries                             |
| [docs/research/merchant-notices.md](docs/research/merchant-notices.md)         | notices of payment gateways and their signatures            |


