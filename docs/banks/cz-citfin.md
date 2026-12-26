# Citfin, spořitelní družstvo (cz-citfin)

| Fact           | Value                                                                                                  |
| -------------- | ------------------------------------------------------------------------------------------------------ |
| Country, codes | CZ, bank code 2060, BIC CITFCZPP [1]                                                                   |
| Service        | "Notifikace" in BankServis, set for each currency, e-mail free, SMS 2 Kč [2]                           |
| State          | active                                                                                                 |
| Senders        | unknown; `citfin.cz` has SPF `~all`, DMARC `p=reject`, DKIM selectors `default`, `selector1`, `selector2` [4] |
| Languages      | unknown                                                                                                |
| Checked        | 2026-12-26                                                                                             |

## Switching it on

BankServis → Dokumenty → Notifikace: account and currency, valid from and to, e-mail address, amount limits, and the events "Tuzemská
příchozí (i odchozí) platba" and "Zahraniční příchozí platba" [3].

## Formats

| Format id | Sent when             | Body    | Attachments | In use       | Evidence | Sample |
| --------- | --------------------- | ------- | ----------- | ------------ | -------- | ------ |
| notice    | chosen movements [3]  | unknown | unknown     | offered 2026 | none     | none, unsupported |
| statement | electronic statement, free [2] | unknown | unknown | offered 2026 | none | none, unsupported |

## Gaps

- The text. Fakturoid reads the amount of a credit and the balance from it, but no debit [5], so such mails exist.
- The manual of BankServis from 2018 only lists the page Notifikace, and the terms from 2026-11-01 do not name the notices [6].
- Searched: price lists, terms, manuals of BankServis and of the API, Fakturoid, iDoklad, FAPI, Redbit, GitHub parsers.

## Sources

Read 2026-12-26.

1. <https://www.cnb.cz/cs/platebni-styk/ucty-kody-bank/>
2. <https://www.citfin.cz/wp-content/uploads/2026/07/Priloha-c.1-VOP-Sazebnik-Citfin-sporitelni-druzstvo.pdf>, published in July 2026; editions are listed at <https://www.citfin.cz/vse-o-citfin/zakladni-informace-o-citfin-sporitelni-druzstvo/>
3. <https://www.fakturoid.cz/podpora/parovani/citfin>
4. DNS answers for `citfin.cz`
5. <https://www.fakturoid.cz/podpora/automatizace/parovani-plateb-s-bankou>
6. <https://www.citfin.cz/wp-content/uploads/2018/10/BankServis-U%C5%BEivatelsk%C3%BD-manu%C3%A1l-Citfin-spo%C5%99iteln%C3%AD-dru%C5%BEstvo.pdf>, the terms from the page in [2]
