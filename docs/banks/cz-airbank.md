# Air Bank (cz-airbank)

| Fact           | Value                                                                                                  |
| -------------- | ------------------------------------------------------------------------------------------------------ |
| Country, codes | CZ, bank code 3030, BIC AIRACZPP [1]                                                                   |
| Service        | "Info o dění na účtu", free by e-mail and in the app, SMS 25 Kč a month [2]                            |
| State          | active                                                                                                 |
| Senders        | `info@airbank.cz` [4][5][8]; SPF published, DMARC `p=quarantine`, DKIM selector `ab` on the notices [8], also `selector1`, `selector2` [6] |
| Languages      | only Czech was found                                                                                   |
| Checked        | 2026-12-26                                                                                             |

## Switching it on

Web banking → Účty a karty → account → Možnosti → Info o dění na účtu → Jiný kontakt → e-mail [3]. In the app: Menu → Nastavení a banka →
Oznámení [7]. Each account is set separately [2].

| Option                                 | Effect                                                           |
| -------------------------------------- | ---------------------------------------------------------------- |
| balance falls, rises or changes by more than X, falls under X | which movements are reported [3]          |
| Posílat i při převodu na vlastní účet  | reports transfers between own accounts [3]                       |
| kolik mám právě na účtu                | a separate notice with the balance only [3]                      |

Statements go to the same address [3].

## Formats

| Format id | Sent when                       | Body    | Attachments | In use                 | Evidence | Sample |
| --------- | ------------------------------- | ------- | ----------- | ---------------------- | -------- | ------ |
| `notice`  | the balance changed             | text    | none        | seen 2026              | `real`   | [`testdata/cz-airbank/notice`](../../testdata/cz-airbank/notice) |
| `notice` with a balance | on chosen days; no movement | text | none  | seen 2026              | `real`   | `balance` in the same directory |
| `notice-card` | a card payment not booked yet | text  | none seen   | fixture of 2026        | `inferred` [9] | [`testdata/cz-airbank/notice-card`](../../testdata/cz-airbank/notice-card) |
| statement | with the statement              | unknown | unknown     | offered 2026           | none     | none, unsupported |

### notice

```
zůstatek na účtu Hlavni číslo 1000000005/3030 se zvýšil o částku 1,00 CZK. Dostupný zůstatek k 10.11.2026 v 18:54 je 512,30 CZK.

Pro úplnost uvádíme detaily této úhrady:

Příchozí úhrada z účtu Novák, Jan číslo 2100000007/2010
Částka: 1,00 CZK
Datum zaúčtování: 10.11.2026
Variabilní symbol: 1337
Konstantní symbol: 1234
Specifický symbol: 123456789
Zpráva pro příjemce: hello gotham!
Kód transakce: 100000000003
```

| Text                                                          | Field                                                     |
| ------------------------------------------------------------- | --------------------------------------------------------- |
| `číslo …/3030`                                                | `account`                                                 |
| `zvýšil`, `snížil`                                            | sign of `amount`                                          |
| `Příchozí úhrada z účtu … číslo …`, `Odchozí úhrada na účet … číslo …` | `counterpartyName`, `counterpartyAccount`; the name can be missing |
| `Částka`                                                      | `amount`, `currency`; EUR seen [4]                        |
| `Datum zaúčtování`                                            | `date`, no time                                           |
| `Variabilní symbol`                                           | `vs`; the line is missing when there is none              |
| `Konstantní symbol`, `Specifický symbol`                      | `ks`, `ss`                                                |
| `Zpráva pro příjemce`                                         | `message`; `Zpráva pro plátce` is the client's own note and is not in the model |
| `Kód transakce`                                               | `bankReference`                                           |
| `Dostupný zůstatek k … je …`                                  | `availableBalance`, with the time of the mail             |

Subjects: `Zvýšení zůstatku na účtu …`, `Snížení zůstatku na účtu …` [4][8]; the balance has `Váš dostupný zůstatek na účtu …` [8].

With an overdraft a second sentence, `Dostupný zůstatek včetně kontokorentu je …`, follows; `availableBalance` is the first one [10].

### notice-card

```
zůstatek na účtu Běžný účet CZK číslo 000000-1000000005/3030 se snížil o částku 123,45 CZK. Dostupný zůstatek k 7.11.2026 v 09:00 je 876,55 CZK.

Pro úplnost uvádíme detaily této úhrady:

Platba kartou (nezaúčtováno) v TESTOVACI OBCHOD, Brno 1, 000
Částka: 123,45 CZK
Karta: 400000******0001
Datum provedení: 7.11.2026
Kód transakce: 900000000001
```

| Text                                  | Field                                                       |
| ------------------------------------- | ----------------------------------------------------------- |
| `Platba kartou (nezaúčtováno) v …`    | `description`, `counterpartyName`; status **`pending`**     |
| `Karta`                               | `card`                                                      |
| `Datum provedení`                     | `date`, in place of `Datum zaúčtování`                      |

The rest is as in `notice`. The first sentence says that the balance fell, although nothing is booked.

## Gaps

- A real card mail, and the text when the card payment is booked. Fakturoid notes that card payments arrive late when the threshold is under
  500 Kč [3].
- The mail about released money (`Uvolnění blokovaných peněz`) is known only from a test [11]. A mail in EUR: only a test text [4].
- The terms let the bank change the look and the format of its banking without notice [12], so a new text can come unannounced.
- Searched: bank help, terms and price list [12], Fakturoid, iDoklad, FAPI, Redbit, SuperFaktura, GitHub parsers.

## Sources

Read 2026-12-26.

1. <https://www.cnb.cz/cs/platebni-styk/ucty-kody-bank/>
2. <https://www.airbank.cz/co-vas-nejvic-zajima/nastaveni-upozorneni-pod-uctem/>
3. <https://www.fakturoid.cz/podpora/parovani/air>
4. <https://github.com/radekhulan/myinvoice/blob/7f21325a606f70a224884589092cd10e50781c5d/api/tests/Unit/Bank/AirBankBankEmailNoticeParserTest.php#L16-L157>
5. <https://github.com/RikudouSage/CzechBankMailParser/blob/e2f1ebdced44f932391374177ed9d854cb239392/src/Providers/AirBankProvider.ts>
6. DNS answers for `airbank.cz`
7. <https://podpora.redbit.cz/navod/parovani-plateb-air-bank/>
8. <https://github.com/landsman/bank-java/blob/4e954b2570f88770eea570802cb7ef96ab781123/.docs/banks/cz/airbank/README.md>, mails in <https://github.com/landsman/bank-java/tree/4e954b2570f88770eea570802cb7ef96ab781123/modules/bank-notifications/src/banks/cz/airbank/fixtures/airbank>
9. <https://github.com/vichpetr/rodinne-finance/blob/1f12d7530ba887a1588698bf6bd369a9f3979a08/apps/web/test/statements/fixtures.ts#L1143-L1155>
10. <https://github.com/hearthlog/hearthlog-module-finance/blob/6da3b49bfe99a38c584a71c0d7f4ae197f538122/test-fixtures/airbank-payment.eml>
11. <https://github.com/festappnet/banksync/blob/3ff8e102fee6245d50e74b619bad664036c9862b/src/email_classify.test.ts#L146>
12. <https://www.airbank.cz/file-download/obchodni-podminky>, file of 2026-07-08; <https://www.airbank.cz/file-download/cenik>, valid from 2025-09-05
