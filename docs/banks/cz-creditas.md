# Banka CREDITAS (cz-creditas)

| Fact           | Value                                                                                                       |
| -------------- | ----------------------------------------------------------------------------------------------------------- |
| Country, codes | CZ, bank code 2250, BIC CTASCZ22 [1]                                                                        |
| Service        | "Notifikace" in Creditas Banking, free [2]                                                                  |
| State          | active; took over Max banka (code 4000), see [cz-none.md](cz-none.md)                                       |
| Senders        | `info@creditas.cz` [4]; SPF published, DMARC `p=none`, DKIM selectors `selector1`, `selector2`, `s1`, `s2` [5] |
| Languages      | only Czech was found                                                                                        |
| Checked        | 2026-12-26                                                                                                  |

## Switching it on

Creditas Banking on the web → Správa → Nastavení → Obecné → Nastavení notifikací → Nová notifikace → O změně na účtu → "Změna zůstatku o více
než" → amount → e-mail [3]. The address has to be confirmed by a link that the bank sends to it [3].

Fakturoid pairs payments only from this older banking. The new banking and the app Creditas One cannot send the notice yet [6].

## Formats

| Format id     | Sent when                | Body    | Attachments | In use       | Evidence | Sample |
| ------------- | ------------------------ | ------- | ----------- | ------------ | -------- | ------ |
| `notice`      | the balance changed      | text    | none seen   | seen 2026    | `real`   | [`testdata/cz-creditas/notice`](../../testdata/cz-creditas/notice) |
| `notice-hold` | the same, a card hold    | text    | none seen   | seen 2026    | `real`   | [`testdata/cz-creditas/notice-hold`](../../testdata/cz-creditas/notice-hold) |
| statement     | statement by e-mail, free [2] | unknown | unknown | price list from 2022 | none | none, unsupported |

### notice, notice-hold

```
zůstatek na účtu 1000000005/2250 se zvýšil o částku 1 000,00 CZK (Příchozí úhrada). Disponibilní zůstatek 23.06.2026 18:43 je 97 163,53 CZK.

Detail platby:
- změna na účtu: 1000000005/2250
- účet protistrany: 1900000007 - banka protistrany: 0800 - datum: 23.06.2026 18:43
- částka: 1 000,00 CZK
- VS: 123456 - disponibilní zůstatek: 97 163,53 CZK
```

The hold:

```
zůstatek na účtu 1000000005/2250 se snížil o částku 315,00 CZK (Blokace). Disponibilní zůstatek 23.06.2026 16:39 je 12 489,48 CZK.

Detail platby:
- změna na účtu: 1000000005/2250
- datum: 23.06.2026 16:39
- částka: 315,00 CZK
- disponibilní zůstatek: 12 489,48 CZK
```

| Text                                       | Field                                                                         |
| ------------------------------------------ | ----------------------------------------------------------------------------- |
| `zvýšil`, `snížil`                         | sign of `amount`; the amount itself has no sign                               |
| `(Příchozí úhrada)`                        | `description`, status `booked`                                                |
| `(Blokace)`                                | `description`, status **`pending`**: a card hold, the booking may come later  |
| `změna na účtu`                            | `account`                                                                     |
| `účet protistrany`, `banka protistrany`    | `counterpartyAccount`, joined: `1900000007/0800`; both are missing on a hold  |
| `datum`                                    | `date`                                                                        |
| `VS`, `KS`                                 | `vs`, `ks`; may follow another value on the same line after ` - `             |
| `disponibilní zůstatek`                    | `availableBalance`                                                            |

Subject: `Notifikace o změně na účtu` [4].

## Gaps

- The text in brackets for an outgoing payment and for a booked card payment; specific symbol, read from `SS` as the other two are; message.
- Notices of Creditas One and Richee. The terms only advise clients to switch notices on [7].
- `creditas.cz` refuses automated requests; [7] was read from a copy of September 2024. The terms of Creditas One from May 2026 define a
  notification as SMS, e-mail or push, seen only as a search result.
- Searched: bank terms and price lists, Fakturoid, iDoklad, Redbit, GitHub parsers.

## Sources

Read 2026-12-26.

1. <https://www.cnb.cz/cs/platebni-styk/ucty-kody-bank/>
2. <https://www.creditas.cz/files/sazebnik-poplatku-fon-ucinny-od-14092022-spdfon-230101.pdf>
3. <https://podpora.redbit.cz/navod/parovani-plateb-creditas/>, <https://www.fakturoid.cz/podpora/parovani/creditas>
4. <https://github.com/radekhulan/myinvoice/blob/7f21325a606f70a224884589092cd10e50781c5d/api/tests/Unit/Bank/CreditasBankEmailNoticeParserTest.php#L16-L97>
5. DNS answers for `creditas.cz`
6. <https://www.fakturoid.cz/podpora/automatizace/parovani-plateb-s-bankou>
7. <https://web.archive.org/web/20240919002837/https://www.creditas.cz/files/op05-ib-241001-vyznacene-zmeny.pdf>
