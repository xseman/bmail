# Bank notice by e-mail: model and grammar

One description for every bank and format this project reads. No specification shared by banks exists,
[standards.md](research/standards.md) says what was searched, so this one is ours. The model follows ISO 20022 `camt.054`; the field by
field mapping to `camt.054`, MT940 and GPC is in the same document. The grammar is drawn from the samples in [`testdata/`](../testdata).

A **notice** is a mail in which a bank or a payment gateway reports movements on an account. "B-mail" is Tatra banka's name for it.

## Outcome

Reading a mail ends in one of five ways. The caller must be able to tell them apart, because a skipped mail can be a missed payment.

| Outcome        | When                                                                                             |
| -------------- | ------------------------------------------------------------------------------------------------ |
| movements      | the format is known and reports one or more movements                                            |
| no movement    | the format is known and reports none: a balance, a sign-in                                       |
| unknown sender | the address in `From` belongs to no bank in the list                                             |
| unknown format | the bank is known, no format fits: an advert, a notice nobody described yet, a changed text       |
| broken notice  | the format fits and a field it always has cannot be read; no partial movement is returned        |

An unknown format or a broken notice is for a person to look at. It is never reported as "no movement". In Go an unknown
sender is `bmail.ErrUnknownSender`, so that a program which reads a whole mailbox can skip it.

## Movement

| Field                                | Rule                                                                                                     |
| ------------------------------------ | -------------------------------------------------------------------------------------------------------- |
| `status`                             | `booked`, `pending` or `rejected`, see [Status](#status); always present                                  |
| `amount`                             | signed decimal, a debit is negative; missing only in a format that prints no sum                          |
| `currency`                           | ISO 4217 letters, for the balances too; missing when the mail prints none                                 |
| `originalAmount`, `originalCurrency` | the sum before conversion, only when its currency differs from `currency`                                 |
| `date`                               | when the bank says the movement happened, see [Date](#date); a text without a date has none, the caller has the `Date` header |
| `account`                            | the account the notice is about                                                                           |
| `card`                               | the masked number of the card                                                                             |
| `counterpartyAccount`                | account of the other side                                                                                 |
| `counterpartyName`                   | name of the other side, for a card payment the merchant                                                    |
| `counterpartyBank`                   | bank of the other side, a BIC or a name                                                                   |
| `vs`, `ss`, `ks`                     | variable, specific and constant symbol, see [Symbols](#symbols)                                           |
| `reference`                          | the payer's reference, whole, also when the symbols were read from it                                     |
| `message`                            | the payer's text for the other side                                                                       |
| `description`                        | what the bank calls the movement                                                                          |
| `bankReference`                      | the bank's own number of the movement                                                                     |
| `balance`                            | booked balance after the movement                                                                         |
| `availableBalance`                   | what can be spent, holds taken off                                                                        |

A field that the mail does not state is left out, it is never guessed. Text is kept as printed; only accounts and cards lose their
spaces. A balance in another currency than the movement is left out, one `currency` covers them all. So are own funds (`Vlastné prostriedky`,
`Vlast.prostr`): they leave the overdraft out, and nothing says whether holds are taken off.

The label decides the field, not a look at the value: `Popis: Jana Vzorova` is a message, also when it holds a name.

`bankReference`, `status` and the sign of `amount` together are the key against processing a mail twice: a refund and a second mail
about the same payment repeat the number.

### Status

| Status     | The mail says                                                                                                      |
| ---------- | ------------------------------------------------------------------------------------------------------------------ |
| `booked`   | the balance changed or the sum was posted: `zvyseny`, `zaúčtovaná`, `zvýšil o`, `zrealizovaný`, `Uznanie konta`     |
| `pending`  | a hold, a card authorisation, an accepted order, a payment a gateway confirmed and will pay out later: `autorizovana`, `Blokace`, `blokada kwoty`; also such a hold that is released, in part or whole, and a refund that the mail does not call booked: a positive amount |
| `rejected` | refused or failed: `Zamítnuto`, `RES=FAIL`, `Odmowa autoryzacji`                                                    |

`booked` needs words that prove it. Without them the movement is `pending`, because the caller may hand over goods for a booked credit.

## From mail to text

1. `From` must hold exactly one address. A mail without a readable one is an error. An empty sender means "the caller vouches for this
   text", so it can only come from the caller, never from a mail.
2. In `multipart/alternative` the plain text wins over HTML, reading both would count a movement twice. Otherwise all text and HTML
   parts are joined in their order, attached ones too: mBank sends the movements as an attached HTML file.
3. The transfer encoding and the declared charset are decoded. An HTML part without one uses its `meta` tag.
4. In HTML every block, table cell and `<br>` ends a line. `head`, `style`, `script` and comments are dropped, entities decoded. A part
   declared as HTML that has no tag at all is plain text, as in `sg-dbs`. One that has a tag and does not start with it is an error, and so
   is a second `Content-Type` or `Content-Transfer-Encoding`: that is how a genuine mail is made to read differently.
5. CRLF becomes a line feed. Any other white space becomes a space, U+00A0, U+202F, a lone CR and U+2028 among them: the bank ends its lines
   with a line feed or a tag, so a line that starts with U+2028 is one of the other side. Zero-width characters and U+FEFF are dropped.
6. Parts that are no text are handed over untouched. An encrypted one (SLSP, VÚB, PGP of Tatra banka) is decrypted by the caller, who then
   passes its text back.

## Grammar

```abnf
notice    = *line 1*movement *line          ; or no movement at all
movement  = heading *( field / payer / line )
heading   = <sentence of the bank with the direction, often with the date, account and amount>
field     = pair / stacked / assignment
pair      = label ":" *SP value LF
stacked   = label [ ":" ] LF value LF
assignment = name "=" value SP
payer     = label ":" 1*line                ; written by the other side, can hold anything
row       = value *( separator value ) LF   ; one movement on one line, without labels
```

| Shape        | What it is                                                    | Formats                                                                                         |
| ------------ | ------------------------------------------------------------- | ----------------------------------------------------------------------------------------------- |
| sentence     | the whole movement in the words of the heading                | `cz-fio` notice-short and notice-balance, `cz-ceskasporitelna` card, `bg-postbank`, `ca-rbc`, `co-bancolombia`, `sg-ocbc` card, `sg-trust`, `sg-uob` |
| heading, pairs | heading, then `label: value`                                | `sk-tatrabanka`, `sk-csob`, `sk-vub`, `cz-airbank`, `cz-ceskasporitelna`, `cz-creditas`, `cz-csob` ceb-info, `cz-fio` notice-full and notice-legacy, `cz-unicredit`, `cz-comgate`, `pl-pkobp`, `de-sparkasse`, `th-kbank`, `jp-smbc`, `jp-smbccard`, `jp-yucho`, `sg-citi`, `sg-ocbc` account |
| heading, stacked | heading, then a label and its value on the next line       | `cz-csob` notice and order, `cz-kb`, `cz-moneta`, `cz-raiffeisenbank`, `sg-dbs`, `sg-hsbc`, `sg-maribank`, `vn-vib` |
| rows         | a table, one movement on a row, the day in its heading        | `cz-mbank`, `pl-mbank`, `sk-tatrabanka` statement                                                 |
| assignments  | `NAME=value` on one line                                      | `sk-tatrabanka` cardpay, comfortpay, tatrapay                                                     |
| JSON         | one flat object                                               | `sk-trustpay`                                                                                     |
| positional   | values in a fixed order between `;`                           | `sk-slsp` sporopay                                                                                |
| printout     | columns laid out for a printer                                | `sk-slsp` notification                                                                            |

Labels are compared without case, diacritics and repeated spaces. Banks print the same label with and without diacritics, and VÚB
loses the letters altogether.

## Values

### Amount

`[sign] digits [currency]` or `currency digits`. The last `,` or `.` separates decimals when one or two digits follow it. Every other
separator (space, `,`, `.`, `'`) separates thousands and stands before exactly three digits. So `1 243,29`, `-1.234,56`, `20,546.00`,
`20,000` and `10 000` read alike in every bank, and `1.23.4` is refused. `x xxx,xx`, a masked balance, is no amount.

The result has the decimals of its currency: `-12.30` EUR, `-5000` JPY. Without a currency it has two.

The sign comes from the bank's words, from a printed `+` or `-`, or from the kind of the service: a gateway mails the merchant about
incoming payments. A notice in which none of them tells the direction is broken, not a credit. `cz-unicredit` is the one exception, its
[document](banks/cz-unicredit.md) says what is assumed and why.

`Kč` is CZK, `€` EUR, `zł` PLN, `円` JPY. `$` depends on the bank.

### Date

With a time it is an instant in the time zone of the bank, with the offset valid that day. Without a time it stays a bare date: midnight
would be a claim the mail does not make. Two-digit years are 20xx. The order of day and month belongs to the format. The day of the
movement wins over the time of the balance.

### Account

As printed, without spaces: an IBAN, `prefix-number/code`, `1100/000000-2600000118` or a masked `238***891`. A bank code that the bank prints
apart is joined, `1900000007` and `0800` give `1900000007/0800`. A holder's name behind the number does not belong to it.

### Symbols

Read from two places only:

- the bank's own field: `Variabilní symbol`, `VS`, `ŠS`, `KS`
- the payer's reference: `/VS…/SS…/KS…` or `VS: …`, any of them, in any order; a label without digits gives nothing

The digits stay as printed, with leading zeros and also when there are more than the ten that the standard allows. Only zeros mean no
symbol.

A number in the payer's message is not a symbol, not even `VS123`: the bank did not mark it, and a phone number, a year or a day looks the
same. A caller who wants to match by it has `message` and decides on their own.

## Text of the other side

The message, the reference and the name are written by whoever sent the money, one cent is enough to reach the mailbox. They must never
change what the bank says.

1. The bank speaks first. When marks of two formats stand in a text, the first one decides. When a sum or an account number stands above it,
   the format is unknown: no known notice begins so, and in a notice of a kind that nobody described the mark can be the text of the other
   side. A bank that names the other side above any sum needs one more proof: in `sg-ocbc` and `de-sparkasse` the heading stands right
   below the only greeting. A partial reversal of `sg-trust` has none, its public sample has lost the line breaks; it is only `pending`.
2. Amount, sign, currency, account, date and status are read from the heading and from labels above the text of the other side.
3. A label that repeats makes the notice broken, because either line can be the forged one. Only a label that the bank prints above any
   text of the other side is harmless inside that text. An account, a sum or a name that the heading has stated too must agree with it.
4. The text of the other side runs to the line that the bank prints after it. Everything in between stays in the field, also when it looks
   like a label, an amount or a heading. `cz-mbank` and `pl-mbank` print one movement on a line. They send HTML, where a line break in a
   title is a space; in plain text a title could end the line as the bank does.
5. A heading opens another movement only in a format that has more of them in one mail, and only below the line that closes the movement
   above it, such as ČSOB's balance. A heading in a text that nothing closes makes the notice broken, and so does a label below the closing
   line.
6. A movement below the text of the other side must repeat what the payer does not know, such as the contract number in `cz-csob`
   ceb-info. `sk-csob` info24 prints nothing like that; there only the 140 characters of a SEPA message keep a whole movement out.

The symbols are the payer's claim too. Whoever matches a payment by `vs` compares the amount as well. So can be a `balance` or a
`bankReference` that stands below the text of the other side: when the bank leaves its line out, nothing tells that the payer wrote one.

## Sender

The domain of `From` picks the bank, a subdomain counts. That stops a mistake, not an attacker: anyone can write any `From`. Whether the
bank wrote the mail is for the caller to check, who has the original bytes and the network:

1. The DKIM signature is valid and its domain is the bank's. It proves who wrote the mail, not who sent it to you.
2. `Content-Type` is the one the bank sent. A signature can leave it out, as ČSOB in Czechia does
   ([a mail of 2020](https://github.com/remp2020/crm-payments-module/blob/2a22d7ac313be95db44636a9f8a8cc3bf99a2fdb/docs/csob.eml)), and with
   another one the same signed bytes read differently. Plain text with a tag in it, declared as HTML, is an error here, see
   [From mail to text](#from-mail-to-text). A mail split into other parts cannot be told: in `cz-csob` ceb-info the message of a payer spans
   lines, so it can hold a whole part. There ask also for `spf=pass` with the bank's domain, written into `Authentication-Results` by your
   own server: then the bank's server delivered the mail.
3. `account` is yours. A client of the same bank can resend a genuine notice of their own account, and its signature stays valid.
4. The notice was not processed before, see the key in [Movement](#movement).
5. The amount and the currency fit: `vs` is written by the payer.

The first check in Go:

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

The gateways of Tatra banka sign their line too (`HMAC`, `ECDSA`, `SIGN`). The signature is not part of the model; a merchant verifies it over
the text of the mail as the bank's manual says.

## Adding a format

1. A sample in `testdata/<bank>/<format>/` with its evidence, see [testdata/README.md](../testdata/README.md). Without a sample there is no
   format.
2. A row and a table of labels in `docs/banks/<bank>.md`.
3. The parser with the same bank and format id.
4. A second sample in which the other side writes text that imitates the bank, when the format prints their text.
