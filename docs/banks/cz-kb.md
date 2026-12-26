# Komerční banka (cz-kb)

| Fact           | Value |
| -------------- | ---------------------------------------------------------------------------------------------------- |
| Country, codes | CZ, bank code 0100, BIC KOMBCZPP [1] |
| Service        | "Oznámení" in MojeBanka, MojeBanka Business and KB+; e-mail free, SMS 3 Kč [2] |
| State          | active; people were moved from MojeBanka to KB+ [15], entrepreneurs and small firms follow in 2026 and 2027 [14]; they set their notices again [3][4] |
| Senders        | MojeBanka `info@kb.cz` [6][11]; SPF `-all`, DMARC `p=quarantine`, no DKIM key under the selectors tried [9]. KB+ `servis@kbinfo.cz` [12]; SPF `-all`, DMARC `p=quarantine`, DKIM selectors `scph0521`, `mta` [9] |
| Languages      | every e-mail is in Czech and English, MojeBanka [2] and KB+ [12] |
| Checked        | 2026-12-26 |

## Switching it on

| Banking   | Path                                                                                        | Address |
| --------- | ------------------------------------------------------------------------------------------- | ------------------------------ |
| MojeBanka | Nastavení → Oznámení → Přidání nového příjemce, then Oznámení o platbách → Platby [2][5]     | any, at most 5 per notice [7] |
| KB+       | web version → Nastavení → Oznámení → Příchozí platby or Odchozí platby → account → E-mail [3][5] | only the contact address [5] |

- MojeBanka filters: type, direction, all or executed payments only, counter-account, VS, SS, minimum amount [5].
- "All" includes payments that the bank rejected [2], so the mail alone does not prove a booking: read `Stav platby`.
- KB+ turned off every existing e-mail notice when it released the new settings [3]. SuperFaktura still says that business accounts in KB+
  cannot send them [8]; the bank [3] and Redbit [5] say they can.
- The bank offers outgoing payments in KB+ [3]; two parsers know only the mail about an incoming one [11][12].
- MojeBanka can also send a one-off notice about a single payment to the payer or the payee [7].
- In MojeBanka the notice can be about payments that are executed, rejected or **waiting for authorisation**, or about all of them [13]. It
  is sent at once or in a batch from 7:00.
- No end date of MojeBanka is published, only that a move to KB+ will be necessary "in the future" [14]. `notice` therefore stays in use for
  companies at least through 2027, and `kb-plus` takes its place.
- The new settings of KB+ need the app of July 2026 [3]. The samples of `kb-plus` are from November 2026, so they show the present text.

## Formats

| Format id      | Sent when                               | Body    | Attachments | In use         | Evidence   | Sample |
| -------------- | --------------------------------------- | ------- | ----------- | -------------- | ---------- | ------ |
| `notice`       | Oznámení o platbách in MojeBanka        | HTML table, one or more movements | PDF [11] | seen 2026 | `inferred`: labels from a real debit, values made up | [`testdata/cz-kb/notice`](../../testdata/cz-kb/notice) |
| `kb-plus`      | Příchozí platby in KB+                  | HTML    | none        | seen 2026      | `real`     | [`testdata/cz-kb/kb-plus`](../../testdata/cz-kb/kb-plus) |
| KB+ outgoing payment | Odchozí platby in KB+             | unknown | unknown     | offered 2026   | none       | none, unsupported |
| card, balance, regular payment, foreign advice | set separately [7] | unknown | unknown | manual from 2016 | none | none, unsupported |
| statement      | agreed in banking or at a branch [10]   | unknown | statement with a digital signature, format not named [10] | news from 2018 | none | none, unsupported |

### notice

```
Odchozí platba
Částka a měna
150,00 CZK
Číslo vašeho účtu
19-1000000005/0100
Číslo protiúčtu
2200000004/0800
Jméno protiúčtu
Vzorová Firma s.r.o.
Datum splatnosti
02.11.2026
Stav platby
Zaúčtováno
Variabilní symbol
7700001
Konstantní symbol

Specifický symbol
0
```

No mail is public. The labels come from a parser written after a real debit, and its author assumes that a credit mirrors it [11].

| Czech                                | English                                   | Field |
| ------------------------------------ | ----------------------------------------- | --------------------------------------- |
| `Příchozí platba`, `Odchozí platba`  | `Incoming payment`, `Outgoing payment`    | sign of `amount`, `description` |
| `Částka a měna`                      | `Amount and currency`                     | `amount`, `currency`; never signed |
| `Číslo vašeho účtu`                  | `Your account number`                     | `account` |
| `Číslo protiúčtu`, `Jméno protiúčtu` | `Counteraccount number`, `Counteraccount name` | `counterpartyAccount`, `counterpartyName` |
| `Datum splatnosti`                   | `Due date`                                | `date`, no time |
| `Stav platby`                        | `Status of the payment`                   | `Zaúčtováno`, `Booked` is `booked`; `Zamítnuto`, `Rejected` is **`rejected`**; the English words are known only from the parser |
| `Variabilní symbol`, `Konstantní symbol`, `Specifický symbol` | `Variable symbol`, `Constant symbol`, `Specific symbol` | `vs`, `ks`, `ss`; the label stays when the value is empty |
| `Zpráva pro příjemce`                | `Message for beneficiary`                 | `message`, known only from the parser |

Subject: `Oznámení o platbách` [11]. An English copy of the block follows the Czech one: it is the same payment, not a second one.

### kb-plus

```
Přijali jsme platbu 1 700,00 Kč na Váš účet
Splatnost: 07. 11. 2026
Z účtu
2100000007/2010
Na účet
1000000005/0100
Zpráva pro příjemce
Variabilní symbol
Konstantní symbol
Specifický symbol
```

| Czech                                | English                                   | Field |
| ------------------------------------ | ----------------------------------------- | --------------------------------------- |
| `Přijali jsme platbu … na Váš účet`  | `We have received the payment … to your account` | `amount`, `currency`; a credit, `booked` |
| `Splatnost`                          | `Due date`                                | `date`; English is month-day-year |
| `Z účtu`                             | `From account`                            | `counterpartyAccount` |
| `Na účet`                            | `To account`                              | `account` |
| `Zpráva pro příjemce`                | `Message for beneficiary`                 | `message` |
| `Variabilní symbol`, `Konstantní symbol`, `Specifický symbol` | `Variable symbol`, `Constant symbol`, `Specific symbol` | `vs`, `ks`, `ss` |

- The payment is stated twice, in Czech and in English, and is one movement. There is no status, balance, name or number of the payment.
- An empty value keeps its label, so the line after a label can be the next label.
- Subject: `Servisní zpráva: Přijali jsme platbu na Váš účet`. Other mails from this sender start with `Servisní zpráva:` too and hold no
  movement [12].

## Gaps

- A real MojeBanka mail: the credit, and any state besides `Zaúčtováno` and `Zamítnuto`, above all the word for a payment that waits for
  authorisation. A KB+ mail with symbols, a message or another currency, and one about an outgoing payment.
- Searched: bank help, help of MojeBanka [13] and manuals, Fakturoid, iDoklad, FAPI, Redbit, SuperFaktura, GitHub parsers. The services show
  only the settings.

## Sources

Read 2026-12-26.

1. <https://www.cnb.cz/cs/platebni-styk/ucty-kody-bank/>
2. <https://www.kb.cz/cs/podpora/ucty-a-platby/jak-vyuzit-notifikace-o-platbach>
3. <https://www.kb.cz/cs/podpora/mobilni-aplikace/vylepsujeme-oznameni-v-kb>
4. <https://www.kb.cz/cs/podnikatele-a-firmy/ostatni-sluzby/fakturoid>
5. <https://www.fakturoid.cz/podpora/parovani/kb>, <https://podpora.redbit.cz/navod/parovani-plateb-komercni-banka/>
6. <https://github.com/RikudouSage/CzechBankMailParser/blob/e2f1ebdced44f932391374177ed9d854cb239392/src/Providers/KomercniBankaProvider.ts#L24-L30>
7. <https://mojebanka.kb.cz/file/cs/mojebanka_prirucka.pdf>, chapter 20, file from 2016 and still online; <https://www.kb.cz/cs/o-bance/novinky/2018/vylepsili-jsme-zasilani-oznameni-o-platbe>
8. <https://pomoc.superfaktura.cz/automaticke-parovani-uhrad-jak-si-nastavim-e-mail-v-internet-bankingu/>
9. DNS answers for `kb.cz` and `kbinfo.cz`; the selector `scph0521` is from [12]
10. <https://www.kb.cz/cs/o-bance/novinky/2018/vypisy-emailem>
11. <https://github.com/foresi/foresi/blob/800a66033cd436fee65a6f8babf415c58594f7f6/src/Country/Integration/Banking/CzechRepublic/KbLabels.php#L14-L181>, senders and settings in <https://github.com/foresi/foresi/blob/800a66033cd436fee65a6f8babf415c58594f7f6/docs/bank-pairing.md>
12. <https://github.com/landsman/bank-java/blob/4e954b2570f88770eea570802cb7ef96ab781123/.docs/banks/cz/kb/README.md>, mails in <https://github.com/landsman/bank-java/tree/4e954b2570f88770eea570802cb7ef96ab781123/modules/bank-notifications/src/banks/cz/kb/fixtures/kb-cz>
13. <https://mojebanka.kb.cz/help_cz/a94.htm>, <https://mojebanka.kb.cz/help_en/a94.htm>, `Last-Modified` 2026-12-09
14. <https://www.kb.cz/cs/podpora/prevod-sluzeb-do-noveho-bankovnictvi>, <https://www.kb.cz/en/entrepreneurs-and-small-businesses/information-about-the-migration-of-services-for-businesses>
15. <https://www.penize.cz/osobni-ucty/489737-komercni-banka-dokoncila-prevod-klientu-do-kb-chysta-dalsi-vylepseni>
