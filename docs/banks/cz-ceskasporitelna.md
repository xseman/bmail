# Česká spořitelna (cz-ceskasporitelna)

| Fact           | Value                                                                                                        |
| -------------- | ------------------------------------------------------------------------------------------------------------ |
| Country, codes | CZ, bank code 0800, BIC GIBACZPX [1]                                                                         |
| Service        | "Informační zprávy" in George [2]; "Obratové notifikace" in George Business [3]                              |
| State          | active; the notice text changed in July 2023 [4]; firms are being moved from Business24 to George Business [16] |
| Senders        | `ceskasporitelna@csas.cz` [2][9]; SPF `-all`, DMARC `p=reject`, DKIM selectors `selector1`, `selector2`, `mail`, `google` [8] |
| Languages      | only Czech was found                                                                                         |
| Checked        | 2026-12-26                                                                                                   |

## Switching it on

| Banking         | Path                                                                                   |
| --------------- | -------------------------------------------------------------------------------------- |
| George          | web → Nastavení → Informační zprávy → Příchozí platby or Odchozí platby → Aktivovat → account → E-mail [2] |
| George Business | Profil → Profil a nastavení uživatele → Notifikace → Vlastní notifikace → Příchozí or Odchozí transakce → Nová notifikace [3] |

- George sends only to the contact address, George Business only to the work address in the profile [2][3]. Services forward the mail.
- George Business filters by account, currency, amount, VS, counter-account and message. It sends on working days from 6:30 to 23:00 and merges
  debits that leave within 30 seconds into one summary notice [3].
- The George Business mail has only "basic information": workspace, amount and type of transaction [3].

## Formats

| Format id   | Sent when                              | Body    | Attachments | In use          | Evidence | Sample |
| ----------- | -------------------------------------- | ------- | ----------- | --------------- | -------- | ------ |
| `notice`    | Příchozí/Odchozí platby in George      | HTML [14] | none seen | since July 2023 | `real`   | [`testdata/cz-ceskasporitelna/notice`](../../testdata/cz-ceskasporitelna/notice) |
| `notice` with a balance | daily; no movement         | text    | none seen   | seen 2026       | `real`   | `balance` in the same directory |
| `card`      | card payment                           | text, one sentence | none seen | seen 2026 | `real`  | [`testdata/cz-ceskasporitelna/card`](../../testdata/cz-ceskasporitelna/card) |
| George Business notice, single and summary | Vlastní notifikace | unknown | unknown | offered 2026 | none | none, unsupported |
| confirmation of an entered payment | after it is signed, to one address [6] | unknown | unknown | offered 2026 | none | none, unsupported |
| order to sign, order not executed | set separately [6] | unknown | unknown | offered 2026 | none | none, unsupported |
| Servis 24 notices | balance change, daily recap, card, failed payment [7] | unknown | unknown | manual from 2017 | none | none, unsupported |

### notice

The newer text with a date [11]. The author copied the wording from real mails and made the numbers up.

```
z účtu 1000000005/0800 odešla platba ve výši 400,00 Kč.
Na účtu zůstává k dispozici 19 880,40 Kč (včetně kontokorentu 1 000,00 Kč).
Vaše Česká spořitelna
Informace o transakci
Datum a čas platby: 20. 11. 2026 10:12
Směr platby: odchozí
Z účtu: 1000000005/0800
Na účet: 2100000007/2010
Částka v měně transakce: 400,00 Kč
Částka v měně účtu: 400,00 Kč
Konstantní symbol: 0
Zpráva pro příjemce: padel 3. 12.
```

| Label                                          | Field                                                                   |
| ---------------------------------------------- | ----------------------------------------------------------------------- |
| `Směr platby: příchozí`, `odchozí`             | sign of `amount`                                                        |
| `Datum a čas platby`                           | `date`; missing in the texts of 2023 and June 2026 [5][10]              |
| `Částka v měně účtu`                           | `amount`, `currency` (`Kč` is CZK)                                      |
| `Částka v měně transakce`                      | `originalAmount`, `originalCurrency` when the currency differs          |
| `Číslo účtu`                                   | `account`; may be missing on a debit, then the first sentence has it, after the name that the owner gave the account: `na účet Osobní účet - Jan 000000-1000000005/0800` [15] |
| `Číslo účtu protistrany`                       | `counterpartyAccount`                                                   |
| `Z účtu`, `Na účet`                            | newer labels; which side is `account` follows from the direction        |
| `Variabilní symbol`, `Konstantní symbol`, `Specifický symbol` | `vs`, `ks`, `ss`; an empty symbol is printed as zeros: `0`, `0000`, `0000000000` |
| `Název protiúčtu`, `Název protistrany`         | `counterpartyName`, seen only in a text written by the author of a test [11] and in a parser [14] |
| `Zpráva pro příjemce`                          | `message`                                                               |
| `Na účtu je nově k dispozici`, `Na účtu zůstává k dispozici` | `availableBalance`; the text can add `(včetně kontokorentu …)` [5] |

First sentence of a credit: `na účet … právě dorazila platba ve výši …` or `na účet … dorazila platba ve výši …` [5]. In the HTML mail of
November 2026 a space stands before its full stop, `1 250,50 Kč .` [14]. Below the labels follows the footer, `Bezpečí Vašich peněz je pro nás
na prvním místě.` or `Jsme tu pro Vás` [14], which is no part of the message.
Subject of the debit: `Odešla platba` [9][10]. The daily balance has `Zůstatek na účtu` [11]
or `Váš zůstatek na účtu …` [14] and can be in another currency [15].

### card

```
potvrzujeme platbu kartou 1111 ve výši 356,00 Kč ze dne 20. 11. 2026 u VZORSPORT s.r.o..
Na účtu 1000000005 je k dispozici 18 204,50 Kč (včetně kontokorentu 1 000,00 Kč).
```

| Text                         | Field                                                                           |
| ---------------------------- | ------------------------------------------------------------------------------- |
| `platbu kartou …`            | `card`, the last four digits; a debit, although neither a sign nor a word says so |
| `potvrzujeme`                | status `pending`: it confirms the payment by card, not its booking              |
| `ve výši …`                  | `amount`, `currency`                                                            |
| `ze dne …`                   | `date`, no time                                                                 |
| `u …`                        | `counterpartyName`; the name can end with a dot before the dot of the sentence  |
| `Na účtu … je k dispozici …` | `account`, without the bank code, can follow its name [15]; `availableBalance`  |

Subject: `Platba kartou u <merchant>` [11]. The same sentence was posted by a user [12].

## Gaps

- Text of the George Business notice and its summary, and of the notice before July 2023. Foreign currency in `notice`.
- A card payment abroad: a test has `(původní částka 17,50 USD)` after the amount [13], no mail with it was found.
- A statement sent by e-mail: not found for George. The building society has its own, see [cz-none.md](cz-none.md).
- Business24, the older banking for companies: no text of its notice was found. Its end has no public date, each firm gets its own notice of
  termination [16].
- Searched: George help, both manuals, Fakturoid, iDoklad, Redbit, GitHub parsers.

## Sources

Read 2026-12-26.

1. <https://www.cnb.cz/cs/platebni-styk/ucty-kody-bank/>
2. <https://www.fakturoid.cz/podpora/parovani/cs>, <https://podpora.redbit.cz/navod/parovani-plateb-ceska-sporitelna/>
3. <https://www.csas.cz/cs/george-help/george-business/domovska-stranka/profile/turnover-notifications>, updated 2026-04-28
4. <https://www.fakturoid.cz/blog/2023/07/26/parovani-s-ceskou-sporitelnou>
5. <https://github.com/radekhulan/myinvoice/blob/7f21325a606f70a224884589092cd10e50781c5d/api/tests/Unit/Bank/RegexBankEmailNoticeParserCsTest.php#L64-L217>
6. <https://www.csas.cz/static_internet/cs/Redakce/EMIL/EMIL/Prilohy/uzivatelska_prirucka_elektronickeho_bankovnictvi.pdf>, version 39 of 2026-12-15
7. <https://www.csas.cz/content/dam/cz/csas/www_csas_cz/dokumenty/produkty/internetove-bankovnictvi/servis-24/S24_prirucka.pdf>, 07/2017
8. DNS answers for `csas.cz`
9. <https://github.com/radekhulan/myinvoice/issues/110>
10. <https://github.com/radekhulan/myinvoice/issues/158>
11. <https://github.com/Joey7500/Mobile-Finance-App/blob/75d8f431f2d2d4244edd5fcd7bb5c056efc784c6/core/domain/src/test/kotlin/io/github/joey7500/vaultflow/domain/ingest/PaymentDetailsParserTest.kt#L18-L105>
12. <https://github.com/radekhulan/myucto/issues/282>
13. <https://github.com/radekhulan/myucto/blob/13d0cd7c7663a117d1acd5fd56df9fea4f5da751/api/tests/Unit/Bank/RegexBankEmailNoticeCardPaymentTest.php#L75>
14. <https://github.com/hearthlog/hearthlog-module-finance/blob/6da3b49bfe99a38c584a71c0d7f4ae197f538122/src/finance/bank-parsers/csas.ts>, written
    after two mails of 22 November 2026, and its `test-fixtures`
15. <https://github.com/vichpetr/rodinne-finance/blob/1f12d7530ba887a1588698bf6bd369a9f3979a08/apps/web/test/statements/fixtures.ts#L825-L1879>,
    mails of December 2026 with the values replaced
16. <https://www.csas.cz/cs/george-help/george-business/pristup-a-podepisovani/pristup-do-george-business/prechod-z-business-24-do-george-business>, updated 2026-01-30
