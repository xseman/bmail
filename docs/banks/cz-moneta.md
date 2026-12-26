# MONETA Money Bank (cz-moneta)

| Fact           | Value                                                                                                        |
| -------------- | ------------------------------------------------------------------------------------------------------------ |
| Country, codes | CZ, bank code 0600, BIC AGBACZPP [1]                                                                         |
| Service        | "Info Servis"; SMS is charged unless the account includes it [2]                                             |
| State          | active; GE Money Bank until the renaming, same code [1]                                                      |
| Senders        | `infoservis@moneta.cz`, `Evypis@moneta.cz` [4]; SPF published, DMARC `p=reject`, DKIM selectors `selector1`, `selector2`, `s1`, `s2`, `email` [5] |
| Languages      | only Czech was found                                                                                         |
| Checked        | 2026-12-26                                                                                                   |

## Switching it on

Web banking → Nastavení → Upozornění – Info Servis → Přidat upozornění → Účty → account → Příchozí platba or Odchozí platba → E-mail [3].
The address is free. The mobile app cannot set it [3].

**Movements under 100 Kč are not reported**: the threshold cannot be lower [2][3].

## Formats

| Format id | Sent when                          | Body | Attachments | In use    | Evidence | Sample |
| --------- | ---------------------------------- | ---- | ----------- | --------- | -------- | ------ |
| `notice`  | "Když mi přijdou peníze", "Když mi odejdou peníze" | HTML | none seen | seen 2026 | `real` for the credit, `inferred` for the debit | [`testdata/cz-moneta/notice`](../../testdata/cz-moneta/notice) |
| card use, failed payment, count of transactions, card instalment, unauthorised overdraft | set separately [2] | unknown | unknown | offered | none | none, unsupported |
| statement ready | "Když mám připraven výpis" [2] | unknown | not stated; the list calls it information about a new statement | offered | none | none, unsupported |

### notice

```
Přišly peníze

Účet:
238***891

Datum:
01.07.2026

Částka:
35 000,00 Kč

Popis:
OKAMŽITÁ ÚHRADA, DOM-AVIZO:202600001 FIRMA DEMO S.R.O., VS: 202600001

Od:
260000007/0300

Disponibilní zůstatek:
64 831,42 Kč

Účetní zůstatek:
64 831,42 Kč
```

| Label                              | Field                                                                       |
| ---------------------------------- | --------------------------------------------------------------------------- |
| `Přišly peníze`, `Odešly peníze`   | sign of `amount`, also the subject                                          |
| `Účet`                             | `account`, masked to the first and last three digits                        |
| `Datum`                            | `date`, no time                                                             |
| `Částka`                           | `amount`, `currency` (`Kč` is CZK), never signed                            |
| `Popis`                            | `description`; holds the payer's text; the last `VS:` fills `vs`            |
| `Od`                               | `counterpartyAccount`, also on a debit in the one test body found           |
| `Disponibilní zůstatek`, `Účetní zůstatek` | `availableBalance`, `balance`                                     |

## Gaps

- A real debit: the one test body has the label `Od`, which does not fit a debit.
- Constant and specific symbol, foreign currency, the HTML itself (the source has the text after the tags were removed).
- Text of the other Info Servis messages, and of GE Money mails.
- `moneta.cz` refuses automated requests, so only the list of messages [2] was read. The file is from November 2018 and no newer one was
  found.
- Searched: message list, Fakturoid, iDoklad, FAPI, Redbit, SuperFaktura, GitHub parsers.

## Sources

Read 2026-12-26.

1. <https://www.cnb.cz/cs/platebni-styk/ucty-kody-bank/>, history of the codes in `kody_bank_CR_zmeny.pdf` there
2. <https://www.moneta.cz/documents/20143/11740752/mmb-info-servis-prehled-zprav.pdf/e3a3b684-1300-d432-41b2-ce4847dbb62e>, `Last-Modified` 2018-11-19
3. <https://www.fakturoid.cz/podpora/parovani/moneta>, <https://podpora.redbit.cz/navod/parovani-plateb-moneta-money-bank/>
4. <https://github.com/radekhulan/myinvoice/blob/7f21325a606f70a224884589092cd10e50781c5d/api/tests/Unit/Bank/MonetaBankEmailNoticeParserTest.php#L16-L84>, senders in <https://github.com/radekhulan/myinvoice/blob/7f21325a606f70a224884589092cd10e50781c5d/api/src/Service/Bank/EmailNotice/Parser/MonetaBankEmailNoticeParser.php>
5. DNS answers for `moneta.cz`
