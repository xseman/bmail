# How it works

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

A new bank is a new file and a line in `banks`, see [Adding a format](spec.md#adding-a-format). The engine is not exported: banks are added here, not in the program that uses the library.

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
