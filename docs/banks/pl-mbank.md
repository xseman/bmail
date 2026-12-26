# mBank (pl-mbank)

| Fact      | Value                                                                                                              |
| --------- | ------------------------------------------------------------------------------------------------------------------ |
| Country   | PL                                                                                                                 |
| Service   | "Powiadomienia SMS/e-mail": SMS after each event, e-mail once a day with all of them [1][2]                        |
| State     | active, in the terms in force since 2026-12-22 [1]                                                                 |
| Senders   | `kontakt@mbank.pl` [5][6]; the bank names only the domain mBank.pl [4]; SPF `-all`, DMARC `p=quarantine` [7]       |
| Languages | Polish; the Czech bank sends a similar daily table, see [cz-mbank](cz-mbank.md)                                    |
| Checked   | 2026-12-26                                                                                                         |

## Switching it on

In the web transaction service, by phone or in a Private Banking office. Not in the mobile application and not in a branch [1].
The order is confirmed by an SMS code or in the application [1]. The bank's own guide is from 2007 [2]: its menu names
are old, but it is the only list found of what can be chosen:

| Option        | Effect                                                                                       |
| ------------- | -------------------------------------------------------------------------------------------- |
| Set of events | ready sets (Standard, Karty, Wszystko and others) or single events                         |
| Amount        | only movements from a chosen sum                                                             |
| Channel       | SMS or e-mail; no e-mail comes for a day without an event                                    |

The fee follows the price list, for each recipient [1]. The price list of 2026-10-22 names only the SMS plans [3].

## Formats

| Format id         | Sent when          | Body | Attachments | In use | Evidence | Sample |
| ----------------- | ------------------ | ---- | ----------- | ------ | -------- | ------ |
| `attachment-2021` | next morning, events of one day | text without values | HTML, `smime.p7s` | seen 2021-05 | `real` [5] | [`testdata/pl-mbank/attachment-2021`](../../testdata/pl-mbank/attachment-2021) |
| `attachment-2026` | the same           | not shown | HTML   | since 2026-07-15 [5], seen 2026-10 | `real` [6] | [`testdata/pl-mbank/attachment-2026`](../../testdata/pl-mbank/attachment-2026) |
| rows `Uznanie na rach.`, `Obciazenie rach.`, `Saldo wyciągu`, refused login or card repayment | chosen events | - | - | printed 2007 | `published` as SMS [2] | none, unsupported |
| mail after each debit, or a monthly list of debits | chosen in the terms [1] | unknown | unknown | offered 2026 | none | none, unsupported |

### attachment-2021, attachment-2026

The mail of 2021 has the subject `mBank - powiadomienie e-mail` and the attachment `Powiadomienie e-mail z 2021-05-07.htm`, iso-8859-2 [5].
The heading of the attachment is `2026-10-04 - Powiadomienie e-mail`. Below it stands `Operacje` (2021) or `Dane banku` and `Dane klienta`
(2026). The rows are the same in both:

```
10:05 mBank: Przelew wych. z rach. 87654321 na rach. NL12...004321 kwota 10000,00 EUR dla STICHTING DEGIRO; WPLATA;
14:40 mBank: Przelew przych. z rach. LT12...004567 na rach. 87654321 kwota 8000,21 EUR od Jan Kowalski; Sent from Re...; Dost. 8000,21 EUR
12:00 mBank: Odmowa autoryzacji 5575***1234: BRAK ŚRODKÓW. REVOLUT**1234* VILNIUS. Naleznosc: 1346,84 PLN. Dostepne: 98,10 PLN.
18:02 mBank: Autoryzacja karty 5575***1234: LIDL SIERAKOWSKIEGO WARSZAWA. Kwota: 36,53 PLN. Dostepne: 61,57 PLN.
```

| Text                                  | Field                                                                                 |
| ------------------------------------- | ------------------------------------------------------------------------------------- |
| day in the heading, time in the row   | `date`                                                                                |
| `Przelew przych.`, `Przelew wych.`    | `description` and the sign of `amount`; booked                                        |
| `z rach.`, `na rach.`                 | `account` and `counterpartyAccount` by the direction; the other one is shortened      |
| `kwota`, `Kwota`, `Naleznosc`         | `amount`, `currency`                                                                  |
| `od`, `dla`                           | `counterpartyName`                                                                    |
| text between the semicolons           | `message`, cut by the bank with `...`                                                 |
| `Dost.`, `Dostepne`                   | `availableBalance`; may be missing on a transfer                                      |
| `Autoryzacja karty`                   | `description`, `card`, then the merchant in `counterpartyName`; pending               |
| `Odmowa autoryzacji`                  | the same; rejected. The reason after the card is not in the model                     |
| `Potwierdzenie poprawnego logowania`  | a login, no movement                                                                  |

A row with any other event makes the whole mail an error, so no movement is lost in silence. A client who chooses all events can get one.

## Gaps

- The mail around the attachment of 2026: not shown in [6].
- E-mail rows for the unsupported events. The guide [2] prints them as SMS and is 19 years old.
- E-mail fee and today's menu path: searched the terms, the price list, the pages on SMS and push notices, and the document list.

## Sources

Read 2026-12-26.

1. Terms for accounts, chapters 13, 18 and 32: <https://pdf.mbank.pl/mbankpl/of/regulaminy/rachunki/regulamin_rachunkow_dla_osob_fizycznych_i_klientow_private_banking_w_ramach_bankowosci_detalicznej_mbanku_s.a._obowiazuje_od_22.12.2026_r.pdf>
2. <https://www.mbank.pl/download/informacje/poradnik.pdf>, file from 2007-04-07
3. <https://pdf.mbank.pl/mbankpl/of/tpio/taryfa-osobyfiz-22-10-2026.pdf>
4. <https://www.mbank.pl/artykuly/dodatkowe-zabezpieczenie-w-naszych-mailach-ktore-wykorzystuje-identyfikacje-wizualna-nadawcy>
5. <https://github.com/hakierspejs/ksiemgowy/blob/c35f7f0af8f4cd626a255152fc8c0cd8ca47ef2c/docs/przykladowy_zalacznik_mbanku.eml>, parser with both layouts <https://github.com/hakierspejs/ksiemgowy/blob/c35f7f0af8f4cd626a255152fc8c0cd8ca47ef2c/ksiemgowy/mbankmail.py>
6. <https://github.com/HolyWalley/money/blob/ea9ed40e635f42b176b827fc5954472d531f0432/src/lib/bank-import/mbank.test.ts>, sender in <https://github.com/HolyWalley/money/blob/ea9ed40e635f42b176b827fc5954472d531f0432/shared/bank-notifications.ts#L12-L13>
7. DNS answers for `mbank.pl`
