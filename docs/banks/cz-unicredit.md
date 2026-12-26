# UniCredit Bank Czech Republic and Slovakia (cz-unicredit)

| Fact           | Value                                                                                                |
| -------------- | ---------------------------------------------------------------------------------------------------- |
| Country, codes | CZ, bank code 2700, BIC BACXCZPP [1]                                                                 |
| Service        | "Notifikace", e-mail free, SMS charged [2]                                                           |
| State          | active; the same company runs the Slovak bank                                                        |
| Senders        | `unicreditbank@unicreditgroup.cz`, `noe@unicredit.eu` [4]; both domains: SPF by Proofpoint, DMARC `p=quarantine`; no DKIM key under the selectors tried [5]. The bank says that its mails come only from `unicreditbank.cz` or `unicreditgroup.cz` [7] |
| Languages      | only Czech was found                                                                                 |
| Checked        | 2026-12-26                                                                                           |

## Switching it on

| Banking  | Path                                                                                |
| -------- | ----------------------------------------------------------------------------------- |
| Personal | web → Nastavení → Notifikace → Transakce → account, direction, e-mail [3]            |
| Business | web → SMS a E-mail zprávy → Transakce [3]                                            |

Options: all, credits or debits; minimum amount; details contain a text; one summary for the whole day instead of a mail per movement [2][3].

## Formats

| Format id       | Sent when              | Body    | Attachments | In use       | Evidence | Sample |
| --------------- | ---------------------- | ------- | ----------- | ------------ | -------- | ------ |
| `notice`        | movement               | HTML with `<br/>`, quoted-printable | none seen | seen 2026 | `real` | [`testdata/cz-unicredit/notice`](../../testdata/cz-unicredit/notice) |
| daily summary   | once a day             | unknown | unknown     | offered 2026 | none     | none, unsupported |
| balance, card   | set separately [2]     | unknown | unknown     | offered 2026 | none     | none, unsupported |
| order accepted  | after a payment is signed [8] | unknown | unknown | offered 2026 | none | none, unsupported; it is no booking |

### notice

```
Dobrý den,
na Vašem účtu č. 1000000005 (CZK) Test právě proběhla transakce s následujícími údaji:
Částka: 20,546.00 CZK
Číslo účtu protistrany: 0-980000005/0600
Název účtu protistrany: PLÁTCE DEMO s.r.o.
Variabilní symbol: 0002026017
Specifický symbol:
Detaily transakce: Faktura 2026017
Datum: 25.05.2026 13:02:31
```

| Label                                              | Field                                                                      |
| -------------------------------------------------- | -------------------------------------------------------------------------- |
| `účtu č. … (CZK)`                                  | `account`, without the bank code; the account currency                     |
| `Částka`                                           | `amount`, `currency`; **a comma in thousands and a decimal dot**           |
| `Číslo účtu protistrany`, `Název účtu protistrany` | `counterpartyAccount` (an empty prefix is `0-`), `counterpartyName`        |
| `Variabilní symbol`, `Specifický symbol`           | `vs`, `ss`; the label stays when the value is empty                        |
| `Detaily transakce`                                | `message`                                                                  |
| `Datum`                                            | `date`                                                                     |

No balance. Subject: `Informace o pohybu na účtu`, seen also with underscores instead of spaces [4].

## Gaps

- A debit: nothing shows how the mail tells it. The parser reads an amount without a sign as a credit and a minus as a debit, because the
  text has no other place for the direction; two other parsers do the same [4][6]. **`inferred`: switch on the notice for credits only.**
- Constant symbol, foreign payment, daily summary.
- `noe@unicredit.eu` does not fit the bank's own list of domains [7], and no mail from `unicreditbank.cz` was found. The library takes all three.
- Searched: bank help and tutorial, payment guide, terms, list of services, manual of the new Online Banking, Fakturoid, iDoklad, FAPI,
  Redbit, GitHub parsers.

## Sources

Read 2026-12-26.

1. <https://www.cnb.cz/cs/platebni-styk/ucty-kody-bank/>
2. <https://www.unicreditbank.cz/cs/obcane/digital/online-banking.html>
3. <https://www.fakturoid.cz/podpora/parovani/unicredit>, <https://podpora.redbit.cz/navod/parovani-plateb-unicredit-bank/>
4. <https://github.com/radekhulan/myinvoice/blob/7f21325a606f70a224884589092cd10e50781c5d/api/tests/Unit/Bank/UnicreditBankEmailNoticeParserTest.php#L16-L74>, senders in <https://github.com/radekhulan/myinvoice/blob/7f21325a606f70a224884589092cd10e50781c5d/api/src/Service/Bank/EmailNotice/Parser/UnicreditBankEmailNoticeParser.php#L32>
5. DNS answers for `unicreditgroup.cz` and `unicredit.eu`
6. <https://github.com/landsman/bank-java/blob/4e954b2570f88770eea570802cb7ef96ab781123/modules/bank-notifications/src/banks/cz/unicredit/java/cz/insuit/bank/notification/Unicredit.java>
7. <https://www.unicreditbank.cz/content/dam/cee2020-pws-cz/cz-dokumenty/dokumenty-produkty/obchodni-podminky/Pravidla-bezpecneho-pouzivani-internetoveho-bankovnictvi-CZ.pdf>, file of 2025-03-04
8. <https://www.unicreditbank.cz/content/dam/cee2020-pws-cz/cz-dokumenty/obcane/digital/Prirucka_pro_platebni_styk_Online_Bankingu.pdf>, file of 2026-02-17
