# bmail

Go library and CLI that read the e-mail a bank sends about an account movement
("b-mail" in Slovakia) and return the transactions in one model, whatever the
bank, language or format.

| Path                   | What it is                                                         |
| ---------------------- | ------------------------------------------------------------------ |
| `<bank>.go`            | one bank, `cz_fio.go`: senders, marks and the layouts that `layout.go` reads |
| `docs/spec.md`         | the common model and message grammar every parser implements       |
| `docs/design.md`       | how the engine reads a mail, in diagrams                           |
| `docs/banks/README.md` | every format with its evidence; a new format gets a row here, a new bank also in `README.md` |
| `docs/banks/<bank>.md` | one bank: how to switch notices on, senders, formats, sources      |
| `docs/watch.md`        | bank documents to follow for changes, with the edition last read; update it with the bank's page |
| `docs/research/`       | what other implementations and standards do                        |
| `testdata/`            | one sample mail per format and case, contract in `testdata/README.md` |
| `.reference/`          | downloaded bank documents, not in git                               |
| `~/.cache/bmail/repos` | cloned repositories, outside the project so their agent files are not loaded |

Bank ids are `<country>-<name>`: `sk-tatrabanka`, `cz-fio`. The same id names
the testdata directory, the document and the parser.

## Evidence

A parser is only as good as the mail it was written against, so every claim
about a format names its evidence:

- `real`: the text is from a mail the bank sent, with values replaced
- `published`: the bank or an invoicing service printed it as an example
- `inferred`: rebuilt from another parser's patterns, nobody showed the mail

"Not found" is a result: write down what was searched and leave the gap open.
A format without a sample stays out of the supported list.

## Rules

- Real people stay out of git. Replace names, account numbers, addresses,
  message ids and symbols with synthetic values of the same shape, also when
  the public source shows them. A synthetic IBAN has valid check digits.
- Third-party code and documents stay out of git. A document links to the
  source with a permalink (commit SHA for GitHub), and calls a design taken from
  another project an inspiration, not a port.
- The repository is in English. Text quoted from a bank keeps its language,
  diacritics and whitespace exactly.
- A credit that the bank has not booked is never reported as booked: a card
  hold, an accepted order and a refused payment have their own status.
- `make test` and `make lint` pass. A linter is silenced only with
  `//nolint:<linter> // <reason>`.
