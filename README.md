<h1 align="center">bmail</h1>

<p align="center">
    <b>Bank notification e-mails in, transactions out.</b><br>
    A Go library and CLI for 34 banks and payment gateways in 11 countries.
</p>

<p align="center">
    <a href="#quick-start">Quick start</a> · <a href="#banks">Banks</a> · <a href="docs/spec.md">Specification</a> · <a href="#how-it-works">How it works</a>
</p>

<p align="center">
    <img src="docs/hero.png" alt="A mail of Tatra banka on the left, the same payment as JSON on the right" width="100%">
</p>

- **One model** for every bank, language and format
- **Tested on mails** that banks sent or published; the few exceptions are [marked](docs/banks/README.md)
- **Safe to read**: a payer's message cannot change the amount, the account or the status
- **No silent gaps**: a mail that cannot be read is an error, never "no payment"

## Quick start

```sh
go install github.com/xseman/bmail/cmd/bmail@latest
bmail notice.eml   # one line of JSON per mail
```

Without a file the mail is read from the standard input. A mail that cannot be read is reported on the standard error and the exit code is 1.

Or from Go:

```go
message, err := bmail.Read(mail) // a whole mail from an io.Reader
if err != nil {
	return err
}

notice, err := bmail.Parse(message)
if err != nil {
	return err // a person must look at it, it can be a missed payment
}

for _, transaction := range notice.Transactions {
	if transaction.Status == bmail.Booked {
		fmt.Println(transaction.Amount, transaction.Currency, transaction.VS)
	}
}
```

> [!IMPORTANT]
> Anyone can write any `From`. Before a payment releases goods, check that the bank signed the mail, that `account` is yours, that the mail
> is not a repeat and that the amount fits. [How to check →](docs/spec.md#sender)

## Banks

| Country                    | Banks and gateways                                                                                                                                                                                                                                                                                                                                                                                                                                  |
| -------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Slovakia**               | [Tatra banka](docs/banks/sk-tatrabanka.md) · [ČSOB](docs/banks/sk-csob.md) · [Slovenská sporiteľňa](docs/banks/sk-slsp.md) · [VÚB](docs/banks/sk-vub.md) · [finby (TrustPay)](docs/banks/sk-trustpay.md)                                                                                                                                                                                                                                            |
| **Czechia**                | [Air Bank](docs/banks/cz-airbank.md) · [Česká spořitelna](docs/banks/cz-ceskasporitelna.md) · [Creditas](docs/banks/cz-creditas.md) · [ČSOB](docs/banks/cz-csob.md) · [Fio](docs/banks/cz-fio.md) · [Komerční banka](docs/banks/cz-kb.md) · [mBank](docs/banks/cz-mbank.md) · [MONETA](docs/banks/cz-moneta.md) · [Raiffeisenbank](docs/banks/cz-raiffeisenbank.md) · [UniCredit](docs/banks/cz-unicredit.md) · [Comgate](docs/banks/cz-comgate.md) |
| **Poland**                 | [mBank](docs/banks/pl-mbank.md) · [PKO BP](docs/banks/pl-pkobp.md)                                                                                                                                                                                                                                                                                                                                                                                  |
| **Germany,&nbsp;Bulgaria** | [Sparkasse](docs/banks/de-sparkasse.md) · [Postbank](docs/banks/bg-postbank.md)                                                                                                                                                                                                                                                                                                                                                                     |
| **Singapore**              | [Citi](docs/banks/sg-citi.md) · [DBS](docs/banks/sg-dbs.md) · [HSBC](docs/banks/sg-hsbc.md) · [MariBank](docs/banks/sg-maribank.md) · [OCBC](docs/banks/sg-ocbc.md) · [Trust](docs/banks/sg-trust.md) · [UOB](docs/banks/sg-uob.md)                                                                                                                                                                                                                 |
| **Japan**                  | [SMBC](docs/banks/jp-smbc.md) · [SMBC Card](docs/banks/jp-smbccard.md) · [Yucho](docs/banks/jp-yucho.md)                                                                                                                                                                                                                                                                                                                                            |
| **Thailand,&nbsp;Vietnam** | [KBank](docs/banks/th-kbank.md) · [VIB](docs/banks/vn-vib.md)                                                                                                                                                                                                                                                                                                                                                                                       |
| **Canada,&nbsp;Colombia**  | [RBC](docs/banks/ca-rbc.md) · [Bancolombia](docs/banks/co-bancolombia.md)                                                                                                                                                                                                                                                                                                                                                                           |

Missing yours? [Issue #1](https://github.com/xseman/bmail/issues/1) lists what we look for and how to send a sample.

## How it works

No standard describes these mails, but most share a shape: a sentence that opens the movement and labels with values below it. One engine
reads the shape, a bank only names its words. [More →](docs/design.md)

```text
 e-mail ──► text ──► bank and format ──► labels ──► fields ──► transactions
                           ▲               ▲
                           │ sender        │ words the bank prints
                         ┌─┴───────────────┴─┐
                         │ one file per bank │
                         └───────────────────┘
```

## Documentation

| Document                        | What it answers                                       |
| ------------------------------- | ----------------------------------------------------- |
| [Specification](docs/spec.md)   | every field, the grammar of the mails, what to trust  |
| [Formats](docs/banks/README.md) | all 58 formats: what each reads and how it was tested |
| [Design](docs/design.md)        | the engine, the patterns, how to add a bank           |
| [Research](docs/research)       | other parsers, standards, payment gateways            |
| [Watch list](docs/watch.md)     | bank documents to follow for changes                  |
