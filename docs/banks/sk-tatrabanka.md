# Tatra banka (sk-tatrabanka)

| Fact           | Value                                                                                                    |
| -------------- | -------------------------------------------------------------------------------------------------------- |
| Country, codes | SK, bank code 1100, BIC TATRSKBX [1]                                                                     |
| Service        | "B-mail" for a current account and for a credit card; push and e-mail are free, SMS by price list [2][3] |
| State          | active; the branch trades as "Raiffeisen banka" [4], see Raiffeisen below                                |
| Senders        | `b-mail@tatrabanka.sk` (movement) [5][6], `vypis_obchodnik@tatrabanka.sk` (card settlement) [7]; SPF `-all`, DKIM `d=tatrabanka.sk s=mta`, DMARC `p=reject` [8] |
| Languages      | the client chooses "Jazyk pre správy"; the Slovak text has no diacritics [5][9]                          |
| Checked        | 2026-12-26; the live site refuses automated reading, so its pages were read in web.archive.org           |

## Switching it on

Internet banking → Nastavenia → B-mail → Vytvoriť nový; also in the mobile app and by the DIALOG Live call centre [2][9].

| Option                                                   | Effect                                                         |
| -------------------------------------------------------- | -------------------------------------------------------------- |
| Spôsob doručenia                                         | E-mail, SMS or push                                            |
| E-mail                                                   | any address, not only the contact one                          |
| Jazyk pre správy                                         | language of the text                                           |
| Vklad väčší alebo rovný sume, Výber väčší alebo rovný sume | thresholds, credit and debit separately                      |
| Denné zostatky na účte                                   | a balance every morning                                        |
| Avízo o nezrealizovanej platbe                           | a notice of a payment that was refused                         |
| Pozdržať nočné správy                                    | nothing is sent at night                                       |
| Správa PGP kľúčov (a tab; "VLOŽIŤ PGP KĽÚČ" in the old internet banking) | the client's PGP key, so the b-mail can be encrypted |

Not sent for movements the core system makes by itself: fees, loan instalments, interest [2]. Not sent for a card operation
without an online authorisation [3]. The bank does not guarantee delivery [10]. **A missing b-mail does not mean a missing movement.**

## Formats

| Format id            | Sent when                                     | Body                    | Attachments | In use               | Evidence    | Sample |
| -------------------- | --------------------------------------------- | ----------------------- | ----------- | -------------------- | ----------- | ------ |
| `bmail`              | credit or debit on the account                | text, UTF-8, no diacritics | none     | 2015 [6] to 2026 [5] | `real`      | `testdata/sk-tatrabanka/bmail` |
| `bmail-savings`      | credit on a savings account                   | text, two lines known   | unknown     | 2026 [15]            | `inferred`  | `testdata/sk-tatrabanka/bmail-savings` |
| `bmail-credit-card`  | a card payment was authorised or returned; the card was repaid | text   | none        | 2026 [15][20]        | `inferred`  | `testdata/sk-tatrabanka/bmail-credit-card` |
| `bmail-credit-card-bill` | the month was closed, no movement         | text                    | none        | 2026 [20]            | `inferred`  | `testdata/sk-tatrabanka/bmail-credit-card-bill` |
| `cardpay`            | result of a CardPay payment                   | `NAME=value`, one line  | none        | manual of 2024 [11]  | `published`, `real` | `testdata/sk-tatrabanka/cardpay` |
| `comfortpay`         | result of a payment by a stored card          | `NAME=value`, one line  | none        | 2016 [16]            | `real`      | `testdata/sk-tatrabanka/comfortpay` |
| `tatrapay`           | result of a TatraPay payment                  | `NAME=value`, one line  | none        | manual 4.0 [12], mail of 2019 | `published`, `real` | `testdata/sk-tatrabanka/tatrapay` |
| `statement`          | card payments of a merchant were settled      | PGP message, a table with `\|` inside | none | 2019 [7]       | `real`      | `testdata/sk-tatrabanka/statement`, the decrypted text |
| `bmail` encrypted    | as `bmail`, with a PGP key set                | unknown                 | unknown     | key tab seen in screenshots [9] | none | none, unsupported |
| b-mail in English    | as `bmail`, English chosen                    | unknown                 | unknown     | offered 2026         | none        | none, unsupported |
| other credit card b-mails | available balance, Limit Alert, due date | unknown | unknown | offered 2026 [2] | none | none, unsupported |
| balance, refused payment | every morning; a payment was refused      | unknown                 | unknown     | offered 2026 [2][10] | none        | none, unsupported |
| account statement    | monthly, quarterly or yearly                  | unknown                 | PDF encrypted with the client's password | offered 2026 [13] | none | none, unsupported |

### bmail

```
7.12.2026 09:07 bol zostatok Vasho uctu SK2411000000002612345678 zvyseny o 25,00 EUR.
uctovny zostatok:                            12 345,67 EUR
aktualny zostatok:                           12 345,67 EUR
disponibilny zostatok:                       12 345,67 EUR

Popis transakcie: Platba 1100/000000-2698765432
Informacia pre prijemcu: Clenske 12 december
Ucet protistrany: MRKVICKA JOZEF
```

| Text                               | Field                                                                       |
| ---------------------------------- | --------------------------------------------------------------------------- |
| `7.12.2026 09:07`                  | `date`, Slovak time; the day and month have no leading zero                 |
| `Vasho uctu …`                     | `account`                                                                   |
| `zvyseny o`, `znizeny o`           | sign of `amount`; the debit wording is in [6]                               |
| `uctovny zostatok`                 | `balance`                                                                   |
| `disponibilny zostatok`            | `availableBalance`                                                          |
| `Popis transakcie`                 | `description`; the part `1100/000000-2698765432` is bank code/account, to `counterpartyAccount` |
| `Informacia pre prijemcu`          | `message`                                                                   |
| `Ucet protistrany`                 | `counterpartyName`: the label says account, the value is a name             |
| `Referencia platitela`             | `reference`, `/VS…/SS…/KS…` to the symbols; it can be a plain number or a name too; seen in 2015 and 2019, not in the 2026 mail |

Subject of the credit in 2026: `Kredit na ucte (ID=123456/261207-1)`. The second number is the date as YYMMDD, the third looks like a
sequence number of the day. A mail of 2019 has `ID=111219/123456-1`, there the first number is the date as DDMMYY. So the id is not
read.

The subject of a debit is `Debet na ucte (ID=…)`: `inferred`, two independent projects quote it with a full id [17][18], a third only
assumes the word `Debet` [19]. A whole mail with it is in the test files of [20], with invented values.

The bank prints these descriptions on its page. It shows them **for SMS**; that the e-mail uses the same ones is an inference [2]:

| Description                          | Movement                    |
| ------------------------------------ | --------------------------- |
| `CCINT 1100/000000-2622222222`       | payment by internet banking; the e-mail in [6] has it too |
| `CSO 1100/000000-2622222222`         | standing order              |
| `CCTB 1100/0000000-2622222222`       | direct debit                |
| `4405*******1111 dom nakup aut`      | card payment, goes to `card` |
| `4405*******1111 dom vyber aut`      | cash machine                |

A card payment is reported when it is authorised, not when it is settled: the current balance (`STAV`, in English `BALANCE`)
does not include the held sum and the available one (`DISP`, `AVAIL`) does [2][10]. Such a notice is `pending`, not `booked`.

The balances can be in another currency than the movement: a debit in USD was followed by balances in EUR [6].

### bmail-credit-card

```
dna 30.6.2026 09:17 bol znizeny zostatok uveroveho ramca Vasej kreditnej karty
o sumu transakcie vo vyske 11.48 EUR
Cislo karty: 4330**1234
Popis transakcie: VZOR 1234, Bratislava SK, dom nakup - autorizovana
```

The amount has a decimal **dot**, the account notice has a comma. `autorizovana` is a hold, so `pending`, and so is a returned payment
(`zvyseny`, `int nakup reverz`), which nothing calls booked. `Disponibilny zostatok` below them is what is left of the credit limit.

The repayment has another heading and another label:

```
dna 20.2.2026 00:00  bol zvyseny zostatok na kartovom ucte o sumu vo vyske 508.20 EUR
Meno karty: 4330**1234
Popis transakcie: Vasa platba - dakujeme
Disponibilny zostatok: 2000.00 EUR
```

It is `booked`. The account that paid sends its own notice of the debit, so one repayment makes two mails.

The texts are from test files whose author says that the bank's words are from real mails and every value is invented [20].

| Mail                  | Subject                                             |
| --------------------- | --------------------------------------------------- |
| payment               | `debet na kreditnej karte (ID=…)`                   |
| returned payment      | `kredit na kreditnej karte (ID=…)`                  |
| repayment             | `Uhrada dlznej sumy na kreditnej karte (ID=…)`      |
| the month was closed  | `Informácia o mesačnej uzávierke kreditnej karty`   |

### bmail-savings

`14.3.2026 10:37 bol zostatok Vasho sporenia Emergency fund zvyseny o 1 000,00 EUR.` The savings account is named and has no number,
so `account` is left out.

### cardpay, comfortpay, tatrapay

Sent to the address in the `REM` parameter of the payment request. The parameters, signatures and test vectors are in
[merchant-notices.md](../research/merchant-notices.md). Three rules matter:

- The two services share the `NAME=value` line and the sender. `SS`, `CS` or `REF` mean TatraPay, there `OK` is `booked`. Without them
  `OK` is `pending`: a successful CardPay mail has `AC` and says that the card was authorised, not that the money came.
- TatraPay sends two mails when the bank does not know the result yet: first `RES=TOUT`, later `OK` or `FAIL` [12]. `TOUT` is `pending`.
- CardPay sends no mail when the address in `REM` is longer than 50 characters [11].

## Raiffeisen

"Raiffeisen banka" is a branch of Tatra banka in the NBS register, not a bank [4]. SuperFaktúra lists it separately among the
banks it can read [14]. Domain `raiffeisen.sk`: SPF `~all`, DMARC `p=reject`, DKIM selectors `mta`, `default`, `selector1`,
`selector2` [8]. No mail from it was found, so whether its text equals `bmail` is open.

## Gaps

- `bmail-savings` is known only from the lines quoted in one parser [15]; a whole mail is missing. No real mail about a credit card was read.
- **Encrypted b-mail:** the only evidence is the key tab in two screenshots [9]. No bank text describes the message. PGP is
  proven only for the card settlement [7].
- Text of the English, balance and refused payment b-mail, and of the other credit card ones. Searched: the b-mail pages in Slovak and English, the price list,
  SuperFaktúra, KROS, iDoklad, Fakturoid, WEXBO, web searches for the phrases of the mail.
- A real debit mail with its headers; the text in [6] has none, the mail in [20] has invented values.
- The XML statement (camt.053) is delivered to the message box of internet banking, not by e-mail; seen only as a search result.

## Sources

Read 2026-12-26.

1. <https://www.primabanka.sk/preview-file/prevodnik-identifikacnych-kodov-bank-18-5-2026-8255.pdf>, list of bank codes valid from 2026-05-18
2. <https://web.archive.org/web/20260214021405/https://www.tatrabanka.sk/sk/personal/ucet-platby/internet-banking/b-mail/>
3. <https://web.archive.org/web/20230314143415/https://www.tatrabanka.sk/files/archiv/cennik-sluzieb/Sadzobnikpoplatkovpreindividualnychklientov.pdf>, note 8
4. <https://subjekty.nbs.sk/sk/>, register valid to 2026-12-25
5. `testdata/sk-tatrabanka/bmail/credit-2026.eml`, private mailbox
6. <https://github.com/tomaj/bank-mails-parser/blob/cc9a6ca87e88bb3eaf2beea2c809c99501dd491f/examples/tatra-banka/mails/outgoing.txt>, dated 2015 in its text
7. <https://github.com/remp2020/crm-payments-module/blob/2a22d7ac313be95db44636a9f8a8cc3bf99a2fdb/src/Commands/TatraBankaStatementMailConfirmationCommand.php#L51> (sender), <https://github.com/tomaj/bank-mails-parser/tree/cc9a6ca87e88bb3eaf2beea2c809c99501dd491f/tests/fixtures/tatrabanka-statement> (text)
8. DNS answers for `tatrabanka.sk` and `raiffeisen.sk`; selectors tried are listed in [sk-none.md](sk-none.md)
9. <https://pomoc.superfaktura.sk/automaticke-parovanie-uhrad-ako-si-nastavim-email-v-internet-bankingu/> with screenshots; <https://akademia.kros.sk/faq/ekonomika-a-podnikanie/nastavenie-e-mailovych-notifikacii-v-internet-bankingu/>
10. <https://web.archive.org/web/20260410230601/https://www.tatrabanka.sk/en/personal/account-payments/internet-banking/b-mail/>
11. <https://web.archive.org/web/20240629092135/https://www.tatrabanka.sk/cardpay/CardPay_technicka_prirucka_HMAC.pdf>, chapters 4.2.1, 4.3.2 and 4.4.4
12. <https://web.archive.org/web/20230328081250/https://www.tatrabanka.sk/tatrapay/TatraPay_technicka_prirucka_HMAC.pdf>
13. <https://web.archive.org/web/20260410223627/https://www.tatrabanka.sk/sk/personal/ucet-platby/emailovy-vypis/>
14. <https://www.superfaktura.sk/blog/automaticke-parovanie-platieb/>
15. <https://github.com/tomee03/ynab-tatrabanka/blob/f119fc78be37091d609de95c41807a51ec423de6/app/email_parser.py#L121-L167>
16. <https://github.com/tomaj/bank-mails-parser/tree/cc9a6ca87e88bb3eaf2beea2c809c99501dd491f/tests/fixtures/tatrabanka-cardpay>
17. <https://github.com/tomee03/ynab-tatrabanka/blob/f119fc78be37091d609de95c41807a51ec423de6/app/imap_client.py#L72>
18. <https://github.com/webiumsk/satflux/blob/22ffb6ba7ba81f2f005aac17f82523b09260b0d8/tests/Unit/BankTransactionDirectionGuesserTest.php#L19>
19. <https://github.com/landsman/bank-java/blob/4e954b2570f88770eea570802cb7ef96ab781123/.docs/banks/sk/tatra/README.md>
20. <https://github.com/JohnMarkinson33/johnmarkinson33.github.io/tree/35379e667e5b6f4ada2a8d9af6bc83ed975431b1/tests/fixtures/bmail>
