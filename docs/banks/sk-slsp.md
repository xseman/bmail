# Slovenská sporiteľňa, SLSP (sk-slsp)

| Fact           | Value                                                                                                       |
| -------------- | ----------------------------------------------------------------------------------------------------------- |
| Country, codes | SK, bank code 0900, BIC GIBASKBX [1]                                                                        |
| Service        | "E-mailové správy" beside push and SMS, retail (George) and business (Business24) [2][3]                    |
| State          | active; the older service was called "Mailbanking" [4]                                                      |
| Senders        | `vypis@slsp.sk` [5][6], `notifikacie@slsp.sk` [6]; SPF `-all`, DMARC `p=reject`, DKIM selectors `default`, `selector1`, `selector2` [7] |
| Languages      | the cover text of the encrypted mail is Slovak and English in one line [8]; no choice is documented         |
| Checked        | 2026-12-26                                                                                                  |

## Switching it on

| Client          | Path                                                                                                        |
| --------------- | ----------------------------------------------------------------------------------------------------------- |
| Business24      | Nastavenia → Notifikácie → Pridať notifikáciu → "20401 \| Notifikácia o obrate na účte" → Typ odoslania: e-mail → address, account, credits only, amount from-to → "Bez šifrovania" → Podpísať [9] |
| George (retail) | only the contact address of the client [10]; another address only at a branch or by the client centre [9]    |

The client can agree on a password that secures the e-mail statements and notices. If they do not choose it, the bank may set it
and tells them [2][3]. The Mailbanking page offers two encodings, "ZIP alebo PGP", chosen in the contract; it still names `pkunzip.exe`
and PGP 7.0, so its age is unknown [4].

"Notifikácia o prijatej QR platbe" is another service: it goes to the operator of the merchant's cash register, not to a mailbox [3].

## Formats

| Format id          | Sent when                              | Body                                | Attachments                     | In use       | Evidence | Sample |
| ------------------ | -------------------------------------- | ----------------------------------- | ------------------------------- | ------------ | -------- | ------ |
| `sporopay`         | result of a SporoPay payment           | text, US-ASCII, one line with `;`   | none                            | 2019 [5]     | `real`   | `testdata/sk-slsp/sporopay` |
| `notification`     | movement, password set                 | one sentence, below                 | ZIP with a password, a text file inside | 2019 [8] | `real` | `testdata/sk-slsp/notification`, the text file |
| notice in PGP      | movement, PGP chosen in the contract   | unknown                             | unknown                         | page without a date [4] | none | none, unsupported |
| plain notice       | movement, "Bez šifrovania"             | HTML or text [9]                    | unknown                         | 2025 [9]     | none     | none, unsupported |
| statement          | daily, weekly, monthly or yearly [11]  | unknown                             | PDF, camt.053 (SEPA XML) or MT940 [12] | offered 2026 | none | none, unsupported |

### notification

The mail itself says only this; subject `Notifikacia`, attachment `K201210.zip` as `application/octet-stream` with `K201210.txt` inside:

```
Sifrovana sprava sa nachadza v prilohe. / Encrypted message is attached.
```

The text file, in Windows-1250, from a mail of 2019-12-10 [8]. The ZIP in that repository has no
password and its file is dated later than the mail. Values here are synthetic:

```
          ____________________________________________________________________
        1 Bezhotovostný vklad                    101219 101219         12.00
         SK7709000000000099000018 Vzorova Jana
         VS:9900000003 KS:0000000308 SS:0000000910
           
          ____________________________________________________________________
          Názov účtu: BU 7800000001
          Čas platnosti: 10.12.2019 17:50:29
          Vklady spolu: 12.00
          Výbery spolu: 0.00
          ____________________________________________________________________
          Zostatok: 168505.90
          Dispozostatok: 168505.90
          Vlastné zdroje: 168505.90
          ____________________________________________________________________
```

| Text                          | Field                                                                                         |
| ----------------------------- | --------------------------------------------------------------------------------------------- |
| `1`                           | looks like the order of the movement, so one notice can probably hold several                  |
| `Bezhotovostný vklad`         | `description`; the direction is in the word `vklad`, the sum has no sign                      |
| `101219 101219`               | `date` as DDMMYY; two dates, their names are not printed                                      |
| `12.00`                       | `amount`, a dot; **no currency is printed**                                                   |
| second line                   | `counterpartyAccount`, `counterpartyName`                                                     |
| `VS:`, `KS:`, `SS:`           | `vs`, `ks`, `ss`, padded with zeros to ten digits                                             |
| `Názov účtu`                  | the name of the client's account; `account` only when the name holds the number, as here      |
| `Čas platnosti`               | time of the balances, not of the movement                                                     |
| `Vklady spolu`, `Výbery spolu` | sums of the notice: a check, not the amount of a movement                                    |
| `Zostatok`, `Dispozostatok`   | `balance`, `availableBalance`                                                                 |
| `Vlastné zdroje`              | not in the model                                                                              |

The module that reads this mail takes the first IBAN as the client's account and `Vklady spolu` as the amount [13]. The IBAN stands beside a
person's name and the account name has another number, so it is read here as the counterparty: `inferred`.
The digits in the file name do not match the date of the mail in any usual order, do not parse them.

### sporopay

`prefix;account;bank code;amount;currency;VS;SS;result;real;signature`; the fields are explained in
[merchant-notices.md](../research/merchant-notices.md). From `vypis@slsp.sk`, subject `Informacia o realizacii platby`.

## Gaps

- Debit, card payment, several movements and foreign currency in `notification`: one credit is the only known example.
- The plain notice, HTML and text; whether the text equals `K201210.txt` is not known. Searched: SuperFaktúra, KROS, Profit365, iDoklad, Fakturoid, bank documents, web searches for
  the phrases of the mail.
- The SporoPay manual was not found.
- MT940 and camt.053 descriptions are linked from [12]; they were not read, and they describe the file, not the mail.

## Sources

Read 2026-12-26.

1. <https://www.primabanka.sk/preview-file/prevodnik-identifikacnych-kodov-bank-18-5-2026-8255.pdf>
2. <https://cdn0.erstegroup.com/content/dam/sk/slsp/www_slsp_sk/documents/zverejnenia/zverejnenie-k-elektronickym-sluzbam.pdf>, valid from 2026-11-11
3. <https://cdn0.erstegroup.com/content/dam/sk/slsp/www_slsp_sk/documents/zverejnenia/zverejnenie-podnikatel-k-elektronickym-sluzbam.pdf>, valid from 2026-12-01
4. <https://www.slsp.sk/sk/ludia/bezpecnost/bezpecnost-mailbankingu>, no date
5. <https://github.com/remp2020/crm-slsp-sporopay-module/blob/38cf938cfa507757f6fae863253f6a73d674f91d/docs/slsp.eml>
6. <https://wiki5.ispadmin.eu/cs/knowledge-base/fakturace-nastaveni-banka-email/>
7. DNS answers for `slsp.sk`
8. <https://github.com/remp2020/crm-slsp-sporopay-module/blob/38cf938cfa507757f6fae863253f6a73d674f91d/docs/slsp_notification.eml>, the sender's domain is masked there
9. <https://pomoc.superfaktura.sk/automaticke-parovanie-uhrad-ako-si-nastavim-email-v-internet-bankingu/>, and a comment of its support from 2025-03-10: "SLSP posiela notifkácie často zaheslované v zip súbore"
10. <https://akademia.kros.sk/faq/ekonomika-a-podnikanie/nastavenie-e-mailovych-notifikacii-v-internet-bankingu/>
11. <https://www.slsp.sk/en/personal/electronic-banking/electronic-bank-statement>
12. <https://www.slsp.sk/en/business/online-banking/electronic-statements>
13. <https://github.com/remp2020/crm-slsp-sporopay-module/blob/38cf938cfa507757f6fae863253f6a73d674f91d/src/Models/MailParser/SlspNotificationMailParser.php>
