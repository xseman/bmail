# Public implementations for Slovak and Czech banks

Checked 2026-12-26. Every public program found that reads the e-mail of a Slovak or Czech bank about a movement, what its code knows
about the text, and which of the readings the samples support. The banks themselves are in [`docs/banks`](../banks), the merchant
services in [merchant-notices.md](merchant-notices.md), other countries in [implementations-world.md](implementations-world.md).

Evidence labels follow [`AGENTS.md`](../../AGENTS.md). A test fixture with invented values counts as `inferred`, also when its author
says that the shape is real.

## 1. Implementations

"Tests" and "samples" say what the repository holds. A sample is the text of a mail, not a regex. NONE as a licence means that no
licence file was found, so the code may be read but not copied.

### Libraries and applications with a sample

| Implementation | Language | Licence | Last commit | Banks and formats | Tests | Samples |
| -------------- | -------- | ------- | ----------- | ----------------- | ----- | ------- |
| [tomaj/bank-mails-parser](https://github.com/tomaj/bank-mails-parser/tree/cc9a6ca87e88bb3eaf2beea2c809c99501dd491f) 5.0.0 | PHP | MIT | 2026-12-06 | Tatra banka b-mail, CardPay, ComfortPay, card statement; ČSOB SK Info 24; ČSOB CZ CEB; VÚB ePlatby | yes | yes, real ones and attacks |
| [remp2020/crm-payments-module](https://github.com/remp2020/crm-payments-module/tree/2a22d7ac313be95db44636a9f8a8cc3bf99a2fdb) | PHP | MIT | 2026-12-07 | downloads mail for tomaj | yes | whole mails in [docs](https://github.com/remp2020/crm-payments-module/blob/2a22d7ac313be95db44636a9f8a8cc3bf99a2fdb/docs/tatrabanka.eml) |
| [remp2020/crm-slsp-sporopay-module](https://github.com/remp2020/crm-slsp-sporopay-module/tree/38cf938cfa507757f6fae863253f6a73d674f91d) | PHP | MIT | 2026-11-18 | SLSP SporoPay, SLSP notification | yes | yes |
| [remp2020/crm-vub-eplatby-module](https://github.com/remp2020/crm-vub-eplatby-module/tree/dd4be9e77e86498bf89bb6e024f35c9694ea53a3) | PHP | MIT | 2026-11-18 | VÚB ePlatby | yes | yes |
| [landsman/bank-java](https://github.com/landsman/bank-java/tree/4e954b2570f88770eea570802cb7ef96ab781123) | Java | Apache-2.0 | 2026-12-15 | Air Bank, ČS, Creditas, ČSOB CZ and SK, Fio, KB+, MONETA, Raiffeisenbank, UniCredit CZ, Tatra banka | yes | yes: Air Bank, Fio and KB+ real, the rest synthetic |
| [radekhulan/myinvoice](https://github.com/radekhulan/myinvoice/tree/7f21325a606f70a224884589092cd10e50781c5d) | PHP | MIT | 2026-12-17 | Air Bank, ČS, Creditas, ČSOB, Fio, MONETA, Raiffeisenbank, UniCredit; a regex per user | yes | yes |
| [radekhulan/myucto](https://github.com/radekhulan/myucto/tree/13d0cd7c7663a117d1acd5fd56df9fea4f5da751) | PHP | MIT base, proprietary modules | 2026-12-26 | as myinvoice, later fixes | yes | yes |
| [karelbartunek/bank-email-aviso](https://github.com/karelbartunek/bank-email-aviso/tree/8e12cfc2b02612612807ac8415730934db8d7333) | PHP | MIT | 2026-12-15 | ČSOB CZ CEB and Moje info HTML, Air Bank | yes | yes |
| [mediahost/mt](https://github.com/mediahost/mt/tree/0df2712c53eda6afb507e655fd2330caaea4bec6) | PHP | NONE | 2024-03-12 | VÚB notice in the body, ČSOB SK Info 24 | no | [two whole mails](https://github.com/mediahost/mt/blob/0df2712c53eda6afb507e655fd2330caaea4bec6/app/extensions/PaymentNotification/testMails/vub.txt) |
| [BurgrLada/fakturan](https://github.com/BurgrLada/fakturan/tree/5276c929a0172687a33a2aa1fc44ca26f08c0d6d) | TypeScript | MIT | 2026-11-19 | Fio, Czech and English | yes | yes |
| [Progressbar/transactions](https://github.com/Progressbar/transactions/tree/25c292e25c2c037ee9ae13f62148169d746e5e88) | Ruby | NONE | 2012-11-02 | Fio | no | two forwarded mails |
| [hearthlog/hearthlog-module-finance](https://github.com/hearthlog/hearthlog-module-finance/tree/6da3b49bfe99a38c584a71c0d7f4ae197f538122) | TypeScript | AGPL-3.0 | 2026-12-26 | Air Bank, ČS, ČSOB Moje info | yes | yes |
| [vichpetr/rodinne-finance](https://github.com/vichpetr/rodinne-finance/tree/1f12d7530ba887a1588698bf6bd369a9f3979a08) | TypeScript | NONE | 2026-12-26 | ČS payment and card, Air Bank card hold, ČSOB accepted order | yes | yes |
| [Hadatko/ha-banking](https://github.com/Hadatko/ha-banking/tree/b623d3d0302e1218f1668833368d6f9642e40e97) | Python | MIT | 2026-11-25 | Air Bank, ČS, mBank CZ daily table | yes | yes |
| [davidesner/cz-rental-management](https://github.com/davidesner/cz-rental-management/tree/fd7f263c2af5731b1868785c25dd76e2b65b5f85) | TypeScript | PolyForm Noncommercial | 2026-12-15 | KB+ | yes | yes |
| [foresi/foresi](https://github.com/foresi/foresi/tree/800a66033cd436fee65a6f8babf415c58594f7f6) | PHP | AGPL-3.0 | 2026-12-22 | KB MojeBanka and KB+ | yes | built in the tests from labels |
| [KvitBit/KvitBit](https://github.com/KvitBit/KvitBit/tree/7981c2d79be7033ee1ba0e17f164d0ed9c2f9ee9) | TypeScript | NONE | 2026-12-26 | Air Bank, ČS, ČSOB, Fio, KB, MONETA, Raiffeisenbank | yes | yes |
| [webiumsk/satflux](https://github.com/webiumsk/satflux/tree/d3fd9855c6846f7fc62f5281796ee78c128cd530) | PHP | MIT | 2026-12-24 | Tatra banka b-mail; SLSP only as a stub | yes | yes |
| [tomee03/ynab-tatrabanka](https://github.com/tomee03/ynab-tatrabanka/tree/f119fc78be37091d609de95c41807a51ec423de6) | Python | NONE | 2026-06-30 | Tatra banka b-mail, savings, credit card | no | in docstrings |
| [JohnMarkinson33/johnmarkinson33.github.io](https://github.com/JohnMarkinson33/johnmarkinson33.github.io/tree/35379e667e5b6f4ada2a8d9af6bc83ed975431b1) | JavaScript | NONE | 2026-12-13 | Tatra banka b-mail, credit card: purchase, refund, repayment, monthly statement | yes | yes, seven whole mails with invented values |
| [Joey7500/Mobile-Finance-App](https://github.com/Joey7500/Mobile-Finance-App/tree/75d8f431f2d2d4244edd5fcd7bb5c056efc784c6) | Kotlin | Apache-2.0 | 2026-11-21 | ČS card, a KB sentence | yes | yes |
| [pupca/mojenajemne](https://github.com/pupca/mojenajemne/tree/a15c25ebb4cbc3df1aae2c9c6ad83ab04a335d15) | Python | NONE | 2026-12-07 | Air Bank | yes | yes |
| [festappnet/banksync](https://github.com/festappnet/banksync/tree/3ff8e102fee6245d50e74b619bad664036c9862b) | TypeScript | MIT | 2026-12-24 | Air Bank; others through rules of the user | yes | yes |
| [vdovhanych/essential-invoice](https://github.com/vdovhanych/essential-invoice/tree/b25636ef9b658d68f0bb8d12b3c4fb52db195169) | TypeScript | MIT | 2026-12-14 | Air Bank | yes | yes |
| [vacuumlabs/NexteriaCRM](https://github.com/vacuumlabs/NexteriaCRM/tree/4cb0e54220638e13688e38020b46193ac67981c5) | Python | NONE | 2016-05-15 | Tatra banka | yes | yes |

### Code without a sample

| Implementation | Language | Licence | Last commit | Banks and formats |
| -------------- | -------- | ------- | ----------- | ----------------- |
| [RikudouSage/CzechBankMailParser](https://github.com/RikudouSage/CzechBankMailParser/tree/e2f1ebdced44f932391374177ed9d854cb239392) | TypeScript | MIT | 2022-02-03 | Air Bank, Equa bank, KB |
| [Filvanecek/bankparserimap](https://github.com/Filvanecek/bankparserimap/tree/6e66ebb62a48513a18d171eeb93f4f1f2ede126f) | PHP | NONE | 2022-11-09 | Creditas, ČSOB, Expobank, Fio, KB, MONETA, Raiffeisenbank |
| [towhans/bankparse](https://github.com/towhans/bankparse/tree/00f03875c09a88692935ce35f7a7ee3b840fbb39) | Perl | MIT | 2014-06-18 | Air Bank, ČS, ČSOB, Fio, KB, mBank, Raiffeisenbank, UniCredit, wording before 2014 |
| [BladeBud/ETS](https://github.com/BladeBud/ETS/tree/291b25a82b1b37931eeab0fef821ee30d2ae7f96) | Java | MIT | 2025-09-02 | Fio |
| [svachaj/sambar-wall](https://github.com/svachaj/sambar-wall/tree/94bde9eb19d34a01040b1ceb803f7d7a8e57a0dc) | Go | MIT with a non-commercial clause | 2026-10-16 | ČSOB CEB |
| [igid26/slsp-parovanie-platieb](https://github.com/igid26/slsp-parovanie-platieb/tree/5e40e87a97edcf9fa8e325f57a174fee54eb14fd) | PHP, WordPress | GPL-2.0 | 2024-04-29 | SLSP statement mail with a ZIP that holds `camt.053` |
| [csob-email-parser 1.0.0](https://registry.npmjs.org/csob-email-parser/-/csob-email-parser-1.0.0.tgz) | TypeScript | MIT | 2021-03-23 | ČSOB; the repository `neonerd/csob-email-parser` is gone |

Sambar-wall is the only one in Go. It is one function inside a mail loop, [which looks for the text `Částka:` and `Variabilní symbol:`](https://github.com/svachaj/sambar-wall/blob/94bde9eb19d34a01040b1ceb803f7d7a8e57a0dc/services/payment-check-service/payment-check-service.go#L142-L174).

[spagi/emailparser](https://github.com/spagi/emailparser/tree/30f98f25ee56d26299de3fc9e8224b77d60b8885) (PHP, 2020-05-06) takes mails with
the text `Info o platbě` and splits `label: value`. It names no bank and has no sample.

### Who uses tomaj

Packagist lists one dependent, `remp/crm-payments-module`. Ten forks were compared through the GitHub API (markoph, mikoczy, version-two,
vik0803, danieljaniga, xamulap, refi93, rootpd, gondik, martinstrycek): none has a commit of its own. The fork of andreabarry1 answers 404
to the comparison. The tags go from 1.0.0 (2015-02-02) to 5.0.0.

## 2. What the code knows, bank by bank

"Right" means that the reading agrees with the text of the samples in [`testdata`](../../testdata).

### Tatra banka, b-mail

Samples: [`bmail`](../../testdata/sk-tatrabanka/bmail), [`bmail-savings`](../../testdata/sk-tatrabanka/bmail-savings), [`bmail-credit-card`](../../testdata/sk-tatrabanka/bmail-credit-card)

| What | Found |
| ---- | ----- |
| Sender | [`b-mail@tatrabanka.sk`](https://github.com/remp2020/crm-payments-module/blob/2a22d7ac313be95db44636a9f8a8cc3bf99a2fdb/src/Commands/TatraBankaMailConfirmationCommand.php#L50) |
| Subject | [`Kredit na ucte (ID=…)`, `Debet na ucte (ID=…)`](https://github.com/landsman/bank-java/blob/4e954b2570f88770eea570802cb7ef96ab781123/modules/bank-notifications/src/banks/sk/tatra/java/cz/insuit/bank/notification/TatraBanka.java#L115) |
| Encoding | ISO-8859-2 7bit [in 2019](https://github.com/remp2020/crm-payments-module/blob/2a22d7ac313be95db44636a9f8a8cc3bf99a2fdb/docs/tatrabanka.eml), no diacritics |
| Heading | [`D.M.YYYY H:MM bol zostatok Vasho uctu … zvyseny\|znizeny o … EUR.`](https://github.com/tomaj/bank-mails-parser/blob/cc9a6ca87e88bb3eaf2beea2c809c99501dd491f/src/Parser/TatraBanka/TatraBankaMailParser.php#L18) |
| Balances | `uctovny zostatok:`, `aktualny zostatok:`, `disponibilny zostatok:`, each can be missing |
| `Popis transakcie:` | `CCINT …`, `CSO …`, `CCTB …`, `Platba 1100/…`, `Platba kartou 4404**3080, …`, the code alone, or no line |
| `Referencia platitela:` | `/VS…/SS…/KS…`, a bare number, free text, empty, an RF creditor reference |
| Other | `Informacia pre prijemcu:`, `Ucet protistrany:` |

| Where they differ | Right |
| ----------------- | ----- |
| tomaj takes a VS from [`vs123` anywhere, then any number in the message, then any number in the reference](https://github.com/tomaj/bank-mails-parser/blob/cc9a6ca87e88bb3eaf2beea2c809c99501dd491f/src/Parser/TatraBanka/TatraBankaMailParser.php#L101-L107); satflux takes [`VS` anywhere in the text](https://github.com/webiumsk/satflux/blob/d3fd9855c6846f7fc62f5281796ee78c128cd530/app/Services/Invoicing/BankImport/TatraBankEmailParser.php#L191); landsman only from [`/VS/SS/KS`](https://github.com/landsman/bank-java/blob/4e954b2570f88770eea570802cb7ef96ab781123/modules/bank-notifications/src/banks/sk/tatra/java/cz/insuit/bank/notification/TatraBanka.java#L124) | landsman: the payer writes the message, `debit-vs-in-message` has a number there that is no symbol |
| landsman allows [ten digits in a symbol](https://github.com/landsman/bank-java/blob/4e954b2570f88770eea570802cb7ef96ab781123/modules/bank-notifications/src/banks/sk/tatra/java/cz/insuit/bank/notification/TatraBanka.java#L124) | wrong for the real mail of 2019, which has eleven (`credit-2019`) |
| tomaj accepts [spaces inside the date](https://github.com/tomaj/bank-mails-parser/blob/cc9a6ca87e88bb3eaf2beea2c809c99501dd491f/src/Parser/TatraBanka/TatraBankaMailParser.php#L18) since 4.1.0 ([PR 20](https://github.com/tomaj/bank-mails-parser/pull/20)) | right, `debit-date-spaces` |
| Only ynab knows [the savings heading `Vasho sporenia`](https://github.com/tomee03/ynab-tatrabanka/blob/f119fc78be37091d609de95c41807a51ec423de6/app/email_parser.py#L129) and the credit card limit | tomaj and landsman do not recognise these mails |

The credit card mails, from the [notes](https://github.com/JohnMarkinson33/johnmarkinson33.github.io/blob/35379e667e5b6f4ada2a8d9af6bc83ed975431b1/docs/plans/zber_dat.md#L68-L160)
and [fixtures](https://github.com/JohnMarkinson33/johnmarkinson33.github.io/tree/35379e667e5b6f4ada2a8d9af6bc83ed975431b1/tests/fixtures/bmail) of JohnMarkinson33.
The author says that the text of the bank is real and only the values are invented, so for us it is `inferred`:

| Mail | Subject | Heading |
| ---- | ------- | ------- |
| purchase | `debet na kreditnej karte (ID=…)` | `dna … bol znizeny zostatok uveroveho ramca Vasej kreditnej karty o sumu transakcie vo vyske 11.11 EUR` |
| refund | `kredit na kreditnej karte (ID=…)` | the same with `zvyseny`; description `…, int nakup reverz` |
| repayment | `Uhrada dlznej sumy na kreditnej karte (ID=…)` | `dna … 00:00  bol zvyseny zostatok na kartovom ucte o sumu vo vyske 1000.00 EUR` |
| monthly statement | `Informácia o mesačnej uzavierke kreditnej karty` | `prebehla mesacna uzavierka Vasej kreditnej karty … s dlznou sumou 900.00 EUR`; no movement |

- The card is under `Cislo karty:`, in the repayment under `Meno karty:`.
- `Disponibilny zostatok:` follows the description. It is what is left of the credit limit, not a balance.
- Amounts have a decimal dot, the account notice has a comma.
- Not sent, by the same notes: fees of the account and the card, a second mail when a card payment is settled.
- A payment by a debit card has the same shape as a transfer.
- The notes show the id of an account notice as `031226/100001-1`, with the date first; our sample of 2026 has
  `123456/261207-1`. Take the date from the text, not from the id.

### Tatra banka, CardPay, ComfortPay and the card statement

Samples: [`cardpay`](../../testdata/sk-tatrabanka/cardpay), [`tatrapay`](../../testdata/sk-tatrabanka/tatrapay), [`comfortpay`](../../testdata/sk-tatrabanka/comfortpay), [`statement`](../../testdata/sk-tatrabanka/statement)

tomaj maps [the parameters](https://github.com/tomaj/bank-mails-parser/blob/cc9a6ca87e88bb3eaf2beea2c809c99501dd491f/src/Parser/TatraBanka/TatraBankaSimpleMailParser.php#L19) and reads [`TIMESTAMP` as UTC](https://github.com/tomaj/bank-mails-parser/blob/cc9a6ca87e88bb3eaf2beea2c809c99501dd491f/src/Parser/TatraBanka/TatraBankaSimpleMailParser.php#L147-L158), which the manual confirms. `RES=FAIL` still gives an ordinary
`MailContent` with an amount, the caller has to look at `getRes()`; here it is `rejected`. `CC` and `TRES` are optional since issues
[7](https://github.com/tomaj/bank-mails-parser/issues/7) and [3](https://github.com/tomaj/bank-mails-parser/issues/3).

The statement comes from [`vypis_obchodnik@tatrabanka.sk`](https://github.com/remp2020/crm-payments-module/blob/2a22d7ac313be95db44636a9f8a8cc3bf99a2fdb/src/Commands/TatraBankaStatementMailConfirmationCommand.php#L51) as [a PGP block](https://github.com/tomaj/bank-mails-parser/blob/cc9a6ca87e88bb3eaf2beea2c809c99501dd491f/src/Parser/TatraBanka/TatraBankaStatementMailParser.php#L74). Inside is a table in windows-1250. The sample
holds the decrypted table, the encrypted mail is a [gap](#5-gaps).

### VÚB

| Format | Sample | Found |
| ------ | ------ | ----- |
| ePlatby | [`eplatby`](../../testdata/sk-vub/eplatby) | a ZIP with a password, one text file inside, labels `Suma`, `VS`, `Stav` |
| Notice in the body | [`notice`](../../testdata/sk-vub/notice) | sender `nonstopbanking@vub.sk`, subject `Upozornenie o zrealizovanej transakcii`, UTF-8 base64, 2015 |

- The text of ePlatby has lost letters (`zrealizovan`). The bank is not to blame: remp converts it with
  [`iconv("UTF-8", "ISO-8859-1//IGNORE")`](https://github.com/remp2020/crm-vub-eplatby-module/blob/dd4be9e77e86498bf89bb6e024f35c9694ea53a3/src/Commands/VubMailConfirmationCommand.php#L113), which drops every letter outside Latin-1. A parser that decodes the file properly sees `zrealizovaný`.
- [mediahost](https://github.com/mediahost/mt/blob/0df2712c53eda6afb507e655fd2330caaea4bec6/app/extensions/PaymentNotification/VUBResolver.php#L20-L21) reads the notice with `vo výške ([0-9,]+) EUR`. It fails on `1 281,00 EUR` and does not
  look at `kreditná`, so a debit would be a credit. The word is the only sign of the direction.

### SLSP

| Format | Sample | Found |
| ------ | ------ | ----- |
| Notification | [`notification`](../../testdata/sk-slsp/notification) | `notifikacie@slsp.sk`, subject `Notifikacia`, an encrypted ZIP with a printout |
| SporoPay | [`sporopay`](../../testdata/sk-slsp/sporopay) | [values between semicolons](https://github.com/remp2020/crm-slsp-sporopay-module/blob/38cf938cfa507757f6fae863253f6a73d674f91d/src/Models/MailParser/SlspMailParser.php#L13) |
| Statement | gap | [subject `Výpis …`](https://github.com/igid26/slsp-parovanie-platieb/blob/5e40e87a97edcf9fa8e325f57a174fee54eb14fd/index.php#L25), a ZIP with [`camt.053`](https://github.com/igid26/slsp-parovanie-platieb/blob/5e40e87a97edcf9fa8e325f57a174fee54eb14fd/index.php#L60); the mail itself reports no movement |

remp reads the printout without decoding windows-1250 ([its pattern has `Èas` for `Čas`](https://github.com/remp2020/crm-slsp-sporopay-module/blob/38cf938cfa507757f6fae863253f6a73d674f91d/src/Models/MailParser/SlspNotificationMailParser.php#L39)) and takes the amount from [`Vklady spolu`](https://github.com/remp2020/crm-slsp-sporopay-module/blob/38cf938cfa507757f6fae863253f6a73d674f91d/src/Models/MailParser/SlspNotificationMailParser.php#L27), the sum of all credits of the printout. With two credits the amount is wrong.

### ČSOB, Slovakia: Info 24

Samples: [`info24`](../../testdata/sk-csob/info24)

| What | Found |
| ---- | ----- |
| Sender, subject | `AdminTBS@csob.sk`, `ČSOB Info 24 - Avízo`; the subject and the body are windows-1250, base64 in `multipart/mixed` |
| Heading | [`dňa … bola na účte … zaúčtovaná suma …`](https://github.com/tomaj/bank-mails-parser/blob/cc9a6ca87e88bb3eaf2beea2c809c99501dd491f/src/Parser/Csob/SkCsobMailParser.php#L17), alone or after `dovoľujeme si Vám oznámiť, že` |
| Labels | `suma:`, `z účtu:`, `banka:`, `detaily platby:`, `názov protiúčtu:`, `referencia platiteľa:`, `informácia pre príjemcu:` |
| End | [`Zostatok na účte po zaúčtovaní sumy platobnej operácie:`](https://github.com/tomaj/bank-mails-parser/blob/cc9a6ca87e88bb3eaf2beea2c809c99501dd491f/src/Parser/Csob/SkCsobMailParser.php#L21) |

| Where they differ | Right |
| ----------------- | ----- |
| tomaj demands that [each balance is the one before plus the amount](https://github.com/tomaj/bank-mails-parser/blob/cc9a6ca87e88bb3eaf2beea2c809c99501dd491f/src/Parser/ParsesBankMail.php#L263-L290) | wrong for a real mail of 2016 (`two-credits-2016`): each balance equals its own amount, 156,40 and 209,50. One balance line for each movement holds in both |
| tomaj falls back to [`VS…` in the message](https://github.com/tomaj/bank-mails-parser/blob/cc9a6ca87e88bb3eaf2beea2c809c99501dd491f/src/Parser/Csob/SkCsobMailParser.php#L116) | not a symbol, see above |
| landsman reads [an amount without a separator of thousands](https://github.com/landsman/bank-java/blob/4e954b2570f88770eea570802cb7ef96ab781123/modules/bank-notifications/src/banks/sk/csob/java/cz/insuit/bank/notification/CsobSk.java#L118) | too strict if the bank prints one; no sample above 999 EUR decides it |
| mediahost [cuts the leading zeros of the VS](https://github.com/mediahost/mt/blob/0df2712c53eda6afb507e655fd2330caaea4bec6/app/extensions/PaymentNotification/CSOBResolver.php#L37) and skips a payment without one | a payment without a VS must not disappear |

### ČSOB, Czechia

Samples: [`ceb-info`](../../testdata/cz-csob/ceb-info), [`notice`](../../testdata/cz-csob/notice), [`order`](../../testdata/cz-csob/order)

| Format | Sender | Subject | Body |
| ------ | ------ | ------- | ---- |
| CEB Info | `notification@csob.cz` | `CEB Info: Zaúčtování platby`, `CEB Info: Payment posted` | UTF-8 quoted-printable text, `Label: value`, one to ten movements |
| Moje info | `noreply@csob.cz` | `Moje info - Avízo` | HTML table; as text the value is on the line under the label |
| Accepted order | not shown | `Moje info - Potvrzení přijetí platebního příkazu` | [`jsme přijali následující příkaz`](https://github.com/vichpetr/rodinne-finance/blob/1f12d7530ba887a1588698bf6bd369a9f3979a08/apps/web/src/statements/alerts.ts#L161): an order, not a movement, `pending` |

Headings of CEB that [the code of tomaj](https://github.com/tomaj/bank-mails-parser/blob/cc9a6ca87e88bb3eaf2beea2c809c99501dd491f/src/Parser/Csob/CsobMailParser.php#L21) knows: `zaúčtovaná transakce typu: …`, `zaúčtována transakce platební kartou`,
`zaúčtovaný SEPA převod`, `zaúčtovaná zahraniční transakce.`, `zaúčtovaná hotovostní transakce.` Labels beyond the usual: `Identifikace`, `Účel platby`, `Reference plátce`, `Adresa plátce`, `Původní částka`.

Where the samples and the expected output of tomaj disagree:

| Case | tomaj 5 | Text |
| ---- | ------- | ---- |
| `trap-forged-in-purpose` | VS `00`, taken from [the last number of the purpose](https://github.com/tomaj/bank-mails-parser/blob/cc9a6ca87e88bb3eaf2beea2c809c99501dd491f/src/Parser/Csob/CsobMailParser.php#L153) | no symbol |
| `trap-account-in-message` | the account that the payer wrote into the message | the account in the bank's own line |
| `credit-identification` | [`Identifikace` replaces the VS](https://github.com/tomaj/bank-mails-parser/blob/cc9a6ca87e88bb3eaf2beea2c809c99501dd491f/src/Parser/Csob/CsobMailParser.php#L172) | both are printed, the VS stays |
| `trap-symbol-after-message` | takes the KS from a line after the message | the bank prints symbols before the message, so the line is the payer's |
| `credit-multiline-message` | keeps the first line and takes a VS from the last one | the message goes on to the balance, the printed symbols are zeros |
| `trap-forged-crlf`, `trap-forged-in-address`, `trap-forged-in-address-blank-line` | the whole mail is refused | readable, the balance line ends the payer's text |
| `cash` | the balance `+11111 CZK` without decimals is not read | a balance |
| every case | drops SS, name, balance and the foreign amount | printed by the bank |

bank-email-aviso handles both templates and cuts a mail [before each `Dne … byla na`](https://github.com/karelbartunek/bank-email-aviso/blob/8e12cfc2b02612612807ac8415730934db8d7333/src/MessageParser/TextMessageParser.php#L92). A payer can write that heading too, and nothing there
compares the number of balances. The HTML of Moje info carries [unused rows in comments](../../testdata/cz-csob/notice/credit-html.eml), one of them `Specifický symbol` with 0.

### Air Bank

Samples: [`notice`](../../testdata/cz-airbank/notice), [`notice-card`](../../testdata/cz-airbank/notice-card)

| What | Found |
| ---- | ----- |
| Sender, subject | `info@airbank.cz`, `Zvýšení zůstatku na účtu …`, `Snížení zůstatku na účtu …`; UTF-8 8bit |
| Heading | [`se zvýšil\|snížil o částku … CZK`](https://github.com/radekhulan/myinvoice/blob/7f21325a606f70a224884589092cd10e50781c5d/api/src/Service/Bank/EmailNotice/Parser/AirBankBankEmailNoticeParser.php#L96), then `Dostupný zůstatek k …` |
| Other side | [`Příchozí úhrada z účtu NAME číslo …`, `Odchozí úhrada na účet …`](https://github.com/landsman/bank-java/blob/4e954b2570f88770eea570802cb7ef96ab781123/modules/bank-notifications/src/banks/cz/airbank/java/cz/insuit/bank/notification/AirBank.java#L141-L144), the name can be missing |
| Labels | `Částka:`, `Datum zaúčtování:`, `Variabilní symbol:`, `Zpráva pro příjemce:`, `Kód transakce:` |
| Card | [`Platba kartou (nezaúčtováno) v …`](https://github.com/vichpetr/rodinne-finance/blob/1f12d7530ba887a1588698bf6bd369a9f3979a08/apps/web/src/statements/alerts.ts#L101), `Karta:`, `Datum provedení:`: a hold |
| No movement | the daily balance, [`Uvolnění blokovaných peněz`](https://github.com/festappnet/banksync/blob/3ff8e102fee6245d50e74b619bad664036c9862b/src/email_classify.test.ts#L146) |

- ha-banking finds the other side only when [its account is at Air Bank too](https://github.com/Hadatko/ha-banking/blob/b623d3d0302e1218f1668833368d6f9642e40e97/custom_components/ha_bank_watch/notices.py#L79) (`/3030`).
- RikudouSage [refuses a mail without a VS](https://github.com/RikudouSage/CzechBankMailParser/blob/e2f1ebdced44f932391374177ed9d854cb239392/src/Providers/AirBankProvider.ts) and reads credits only.
- essential-invoice also reads [EUR](https://github.com/vdovhanych/essential-invoice/blob/b25636ef9b658d68f0bb8d12b3c4fb52db195169/backend/src/services/bankParsers/airbank.ts#L44); no sample of such a mail was found.

### Fio banka

Samples: [`notice-full`](../../testdata/cz-fio/notice-full), [`notice-legacy`](../../testdata/cz-fio/notice-legacy), [`notice-short`](../../testdata/cz-fio/notice-short)

| Template | Heading | Notes |
| -------- | ------- | ----- |
| Legacy | [`Příjem na kontě: …`, `Výdaj na kontě: …`](https://github.com/radekhulan/myinvoice/blob/7f21325a606f70a224884589092cd10e50781c5d/api/src/Service/Bank/EmailNotice/Parser/FioBankEmailNoticeParser.php#L132), with or without diacritics | often no currency; used since 2012 |
| Sentence | [`zůstatek účtu … se … zvýšil o …`](https://github.com/radekhulan/myinvoice/blob/7f21325a606f70a224884589092cd10e50781c5d/api/src/Service/Bank/EmailNotice/Parser/FioBankEmailNoticeParser.php#L55) | the short notice ends here, the full one goes on with labels |
| English | [`balance of account …`](https://github.com/radekhulan/myinvoice/blob/7f21325a606f70a224884589092cd10e50781c5d/api/src/Service/Bank/EmailNotice/Parser/FioBankEmailNoticeParser.php#L61), `CZK 1.00`, `10/25/2026` | month first, decimal point |

- Sender `automat@fio.cz`; news come from `noreply@fio.cz`.
- Progressbar looks for [`vydej`](https://github.com/Progressbar/transactions/blob/25c292e25c2c037ee9ae13f62148169d746e5e88/lib/fio_bank_mail.rb#L22) in the subject, the bank writes `vydaj`: every debit is taken for a credit.
- ETS reads [`VS:` and `Částka:`](https://github.com/BladeBud/ETS/blob/291b25a82b1b37931eeab0fef821ee30d2ae7f96/src/main/java/ruzicka/ets/service/EmailCheckerService.java#L161-L173) and never the direction.
- myinvoice took a missing currency for CZK ([issue 160](https://github.com/radekhulan/myinvoice/issues/160)). In our model it stays out.
- [fakturan](https://github.com/BurgrLada/fakturan/blob/5276c929a0172687a33a2aa1fc44ca26f08c0d6d/src/lib/bank-notices/fio.ts#L71) has patterns without unbounded repetition, so that a hostile mail cannot slow them down.

### Komerční banka

| Format | Sample | Found |
| ------ | ------ | ----- |
| KB+ | [`kb-plus`](../../testdata/cz-kb/kb-plus) | `Komerční banka <servis@kbinfo.cz>`, subject `Servisní zpráva: Přijali jsme platbu na Váš účet`, HTML, Czech and English block |
| MojeBanka | [`notice`](../../testdata/cz-kb/notice) | `info@kb.cz`, HTML and a PDF, label above value, Czech and English block, `Stav platby` |

- The payment is stated twice, in two languages. foresi reads both and [refuses a mail in which they disagree](https://github.com/foresi/foresi/blob/800a66033cd436fee65a6f8babf415c58594f7f6/src/Country/Integration/Banking/CzechRepublic/KbNotificationParser.php#L321-L338). A parser that counts headings reports two payments.
- foresi has [the most complete list of labels](https://github.com/foresi/foresi/blob/800a66033cd436fee65a6f8babf415c58594f7f6/src/Country/Integration/Banking/CzechRepublic/KbLabels.php#L64-L84) and [a closed list of states](https://github.com/foresi/foresi/blob/800a66033cd436fee65a6f8babf415c58594f7f6/src/Country/Integration/Banking/CzechRepublic/KbLabels.php#L179-L181); `Zamítnuto` is no payment. RikudouSage and bankparserimap do not read the
  state, so they count a refused payment as a credit.
- RikudouSage reads [only the English labels](https://github.com/RikudouSage/CzechBankMailParser/blob/e2f1ebdced44f932391374177ed9d854cb239392/src/Providers/KomercniBankaProvider.ts).
- [cz-rental-management](https://github.com/davidesner/cz-rental-management/blob/fd7f263c2af5731b1868785c25dd76e2b65b5f85/core/lib/kb-email-parser.ts#L1-L8) describes the HTML of KB+: a label and its value are two neighbouring `span`.

### Česká spořitelna

Samples: [`notice`](../../testdata/cz-ceskasporitelna/notice), [`card`](../../testdata/cz-ceskasporitelna/card)

- Sender `ceskasporitelna@csas.cz` (`automat@csas.cz` stands only in tests of myinvoice and myucto); subjects `Přišla platba`, `Odešla platba`, `Platba kartou u …`, `Zůstatek na účtu`.
- Two generations of labels: `Číslo účtu:` with `Číslo účtu protistrany:`, and `Z účtu:` with `Na účet:`. In the second the
  own account is on the left or on the right by direction, [which myinvoice solves by the word in the heading](https://github.com/radekhulan/myinvoice/blob/7f21325a606f70a224884589092cd10e50781c5d/api/src/Service/Bank/EmailNotice/Parser/RegexBankEmailNoticeParser.php#L122-L124).
- The card mail is a sentence: `potvrzujeme platbu kartou 1111 ve výši … ze dne … u …`. It confirms the payment, the balance has not
  moved by it, so it is `pending`.
- A card payment abroad prints `(původní částka 17,50 USD)`. myucto booked the foreign sum as CZK
  ([issue 390](https://github.com/radekhulan/myucto/issues/390)); rodinne-finance refuses such a mail.

### Raiffeisenbank

Samples: [`notice`](../../testdata/cz-raiffeisenbank/notice), [`notice-card`](../../testdata/cz-raiffeisenbank/notice-card)

- `info@rb.cz`, subject `Pohyb na účtě`, label and value on separate lines or glued together. [The name follows the account without a space](https://github.com/radekhulan/myinvoice/blob/7f21325a606f70a224884589092cd10e50781c5d/api/src/Service/Bank/EmailNotice/Parser/RaiffeisenbankEmailNoticeParser.php#L100-L107).
- Thousands are separated by a dot in some mails. bankparserimap turns [`1.234,56` into `1.234.56`](https://github.com/Filvanecek/bankparserimap/blob/6e66ebb62a48513a18d171eeb93f4f1f2ede126f/src/Banks/Parser.php#L58-L61), a float of 1.234.
- A card payment repeats the date in ISO form ([myucto 234](https://github.com/radekhulan/myucto/issues/234)); the VS can be missing.

### MONETA, Creditas, UniCredit, mBank

| Bank | Sender | Subject | What the code knows | Sample |
| ---- | ------ | ------- | ------------------- | ------ |
| MONETA | [`infoservis@moneta.cz`, `Evypis@moneta.cz`](https://github.com/radekhulan/myinvoice/blob/7f21325a606f70a224884589092cd10e50781c5d/api/src/Service/Bank/EmailNotice/Parser/MonetaBankEmailNoticeParser.php#L49) | not shown | `Účet:`, `Datum:`, `Částka:`, `VS:`, `Od:`, `Popis:`; the own account can be masked | [`notice`](../../testdata/cz-moneta/notice) |
| Creditas | [`info@creditas.cz`](https://github.com/radekhulan/myinvoice/blob/7f21325a606f70a224884589092cd10e50781c5d/api/src/Service/Bank/EmailNotice/Parser/CreditasBankEmailNoticeParser.php#L56) | `Notifikace o změně na účtu` | [direction only from `se zvýšil\|snížil`](https://github.com/radekhulan/myinvoice/blob/7f21325a606f70a224884589092cd10e50781c5d/api/src/Service/Bank/EmailNotice/Parser/CreditasBankEmailNoticeParser.php#L102-L103), the account and the bank code of the other side on two lines; `Blokace` is a hold | [`notice`](../../testdata/cz-creditas/notice), [`notice-hold`](../../testdata/cz-creditas/notice-hold) |
| UniCredit | [`unicreditbank@unicreditgroup.cz`, `noe@unicredit.eu`](https://github.com/radekhulan/myinvoice/blob/7f21325a606f70a224884589092cd10e50781c5d/api/src/Service/Bank/EmailNotice/Parser/UnicreditBankEmailNoticeParser.php#L32) | `Informace_o_pohybu_na_účtu` | thousands with a comma, decimals with a dot; no word for the direction in the sample | [`notice`](../../testdata/cz-unicredit/notice) |
| mBank | [`kontakt@mbank.cz`](https://github.com/Hadatko/ha-banking/blob/b623d3d0302e1218f1668833368d6f9642e40e97/custom_components/ha_bank_watch/notices.py#L120) | `mBank – Email Push` | a signed mail around 06:30, the table of the day before is an attached HTML file | [`daily-table`](../../testdata/cz-mbank/daily-table) |

mBank prints the time in minutes and no number of the movement: two equal payments in one minute are two rows (`same-minute`), so a
filter against duplicates may not drop them inside one mail.

## 3. Traps

| Trap | Solved by | Wrong in | Sample |
| ---- | --------- | -------- | ------ |
| Payer text imitates `Částka:` or `suma:` | tomaj [blanks the payer's lines before the bank's are read](https://github.com/tomaj/bank-mails-parser/blob/cc9a6ca87e88bb3eaf2beea2c809c99501dd491f/src/Parser/ParsesBankMail.php#L406); landsman refuses a labelled line after the message | sambar-wall takes any line that contains the label; mediahost cuts the mail at each heading | `trap-amount-in-message` |
| Payer text imitates a whole movement | tomaj and landsman by the chain of balances, which refuses the real mail of 2016 | bank-email-aviso splits there | `trap-heading-in-message`, `trap-forged-*` |
| A payer line that looks like the end of the message | nobody: tomaj ends it at [a full account, symbol or balance line](https://github.com/tomaj/bank-mails-parser/blob/cc9a6ca87e88bb3eaf2beea2c809c99501dd491f/src/Parser/ParsesBankMail.php#L538) | tomaj takes a forged account | `trap-account-in-message`, `trap-forged-after-balance-word` |
| VS in the message | landsman does not read it | tomaj, satflux | `debit-vs-in-message`, `credit-vs` |
| U+00A0, U+2009, U+202F in amounts | tomaj [one class for all](https://github.com/tomaj/bank-mails-parser/blob/cc9a6ca87e88bb3eaf2beea2c809c99501dd491f/src/Parser/MailWhitespace.php#L14), KvitBit, fakturan | [bankparserimap](https://github.com/Filvanecek/bankparserimap/blob/6e66ebb62a48513a18d171eeb93f4f1f2ede126f/src/Banks/Parser.php#L58) is safe by accident, it drops everything but digits; patterns with ` ` fail | nearly every ČSOB sample |
| CR, CRLF, U+2028 | tomaj [splits at the exotic ones only when the mail has no LF](https://github.com/tomaj/bank-mails-parser/blob/cc9a6ca87e88bb3eaf2beea2c809c99501dd491f/src/Parser/ParsesBankMail.php#L69), KvitBit [turns all into LF](https://github.com/KvitBit/KvitBit/blob/7981c2d79be7033ee1ba0e17f164d0ed9c2f9ee9/packages/core/src/modules/bankMovements/parsers/util.ts#L48) | a pattern with `^…$` that sees one line, or two where the bank printed one | `trap-forged-cr`, `trap-forged-line-separator`, `trap-forged-crlf` |
| U+FEFF inside the text | tomaj [drops it](https://github.com/tomaj/bank-mails-parser/blob/cc9a6ca87e88bb3eaf2beea2c809c99501dd491f/src/Parser/ParsesBankMail.php#L51) | patterns anchored at the start | Air Bank samples end with it |
| Missing diacritics | myinvoice, KvitBit, ha-banking fold the text and the labels | RikudouSage, mediahost | Fio legacy, Tatra banka |
| Broken charset | myinvoice [reads bytes that are not valid UTF-8 as windows-1250](https://github.com/radekhulan/myinvoice/blob/7f21325a606f70a224884589092cd10e50781c5d/api/src/Service/Bank/EmailNotice/EmailCharsetNormalizer.php#L11-L20); before that it dropped them | remp for VÚB drops the letters | `sk-vub/eplatby/paid-lost-letters` |
| Quoted-printable decoded twice | fixed in myinvoice ([issue 158](https://github.com/radekhulan/myinvoice/issues/158)): `=aa` in a link became a byte and the whole text broken | nobody seen now | none |
| Several movements in one mail | tomaj `parseAll`, landsman `readAll`, bank-email-aviso `parseAll`, ha-banking | everybody else returns the first | `five-credits-en`, `two-credits-and-debit`, `daily-table` |
| Foreign currency | myucto after issue 390 | mediahost and RikudouSage accept one currency and ignore the rest | `foreign`, `debit-foreign`, `debit-foreign-currency` |
| Currency not printed | myinvoice takes the account's | a default of CZK | `cz-fio/notice-legacy` |
| Card hold, accepted order, refused payment | landsman (Creditas `Blokace`), rodinne-finance (Air Bank, ČSOB), foresi (KB) | everybody else reports a payment | `notice-hold`, `notice-card/hold`, `order/accepted`, `credit-rejected` |
| Rows in HTML comments | libraries that drop comments, [`strip_tags`](https://github.com/karelbartunek/bank-email-aviso/blob/8e12cfc2b02612612807ac8415730934db8d7333/src/MessageParser/HtmlToText.php#L17) among them | nobody seen; a hand-written `<[^>]+>` would keep the text | `credit-html` |
| Sender checked by a part of the text | tomaj [compares the end of the host](https://github.com/tomaj/bank-mails-parser/blob/cc9a6ca87e88bb3eaf2beea2c809c99501dd491f/src/Parser/SenderHost.php#L14), myinvoice [names the attack](https://github.com/radekhulan/myinvoice/blob/7f21325a606f70a224884589092cd10e50781c5d/api/src/Service/Bank/EmailNotice/Parser/SenderDomain.php#L10) `csob.cz.evil.com` | [bank-email-aviso](https://github.com/karelbartunek/bank-email-aviso/blob/8e12cfc2b02612612807ac8415730934db8d7333/src/MessageParser/TextMessageParser.php#L67), [sambar-wall](https://github.com/svachaj/sambar-wall/blob/94bde9eb19d34a01040b1ceb803f7d7a8e57a0dc/services/payment-check-service/payment-check-service.go#L142), [ETS](https://github.com/BladeBud/ETS/blob/291b25a82b1b37931eeab0fef821ee30d2ae7f96/src/main/java/ruzicka/ets/service/EmailCheckerService.java#L155) | none, it is not in the text |
| Forged `From` | landsman verifies DKIM with a key proven by DNSSEC, KvitBit [takes DKIM or SPF of the bank's domain](https://github.com/KvitBit/KvitBit/blob/7981c2d79be7033ee1ba0e17f164d0ed9c2f9ee9/packages/core/src/modules/bankMovements/auth.ts#L5) | the rest trust the header | none |
| Money as a float | tomaj, landsman, KvitBit keep whole units or decimals | RikudouSage, bankparserimap, bank-email-aviso, satflux, mediahost, Nexteria, remp SLSP | none |
| Date missing or wrong | tomaj [refuses 31.2.](https://github.com/tomaj/bank-mails-parser/blob/cc9a6ca87e88bb3eaf2beea2c809c99501dd491f/src/Parser/BankDate.php#L72) | remp SporoPay [sets the time of the download](https://github.com/remp2020/crm-slsp-sporopay-module/blob/38cf938cfa507757f6fae863253f6a73d674f91d/src/Models/MailParser/SlspMailParser.php#L13) | none |

## 4. What to take from tomaj 5

The design is an inspiration, no code is ported.

| Idea | Verdict for Go |
| ---- | -------------- |
| Payer text is set apart before the bank's fields are read | take, it is the core of the parser |
| Known end of the payer text | take only the balance line; an account or symbol line can be written by the payer |
| Chain of balances | do not demand it, the 2016 mail breaks it; count one balance line for each movement |
| All spaces and line ends made equal once, at the entry | take, before any pattern; tomaj repeats the class in every pattern instead |
| Real dates only, zone of the bank | take, `time.ParseInLocation` refuses 31.2. by itself |
| End of the sender's host compared | take, a few lines |
| Money in whole units with a currency | take the exactness; a decimal string is enough for the output |
| One entry that finds the bank, an error when two fit | take as one function and a list of formats |
| [Attack fixtures](https://github.com/tomaj/bank-mails-parser/tree/cc9a6ca87e88bb3eaf2beea2c809c99501dd491f/tests/fixtures) | take the idea of a forged twin for each format |
| `parse` and `tryParse` | leave out, Go returns `(value, error)` |
| Nine exception classes | leave out, two or three sentinel errors tell the caller what to do |
| `Money`, `Currency`, `Iso4217` classes | leave out, there is no arithmetic |
| VS guessed from the message and the purpose | leave out, see section 3 |
| PGP inside the parser | leave out, the caller decrypts and passes the text |
| Constructor with a passphrase that hides itself in dumps ([issue 51](https://github.com/tomaj/bank-mails-parser/issues/51)) | not needed without PGP |
| Parsing the raw MIME | take, `net/mail` and `mime` do it; tomaj leaves it to the caller and [issue 53](https://github.com/tomaj/bank-mails-parser/issues/53) shows what goes wrong: `VS=12345=\n67` |

From others: a refusal when two statements of one payment differ (foresi, landsman), a strict reader for proof apart from a tolerant one for
import ([satflux](https://github.com/webiumsk/satflux/blob/d3fd9855c6846f7fc62f5281796ee78c128cd530/app/Services/Invoicing/BankImport/TatraBankSepaEvidenceParser.php#L94)), and bounded patterns (fakturan; Go's `regexp` is linear, so nothing has to be done).

### Fixtures of tomaj without a sample here

| Fixture | Why |
| ------- | --- |
| `csob-cz/`: `dosla-platba-kratka`, `viac-transakcii-kratke`, `nazov-pred-uctom`, `utok-symbol-vs`; `vub/`: `platba-123`, `platba-sign`; `tatrabanka-cardpay/`: `sign-a-hmac`; `csob-sk/`: `utok-fantom-viac-riadkov` | text or an order of lines made up by the author, no mail has it |
| `csob-cz/`: `ucel-platby-ab12`, `-fv`, `-inv`, `-bez-zostatku`, `zahranicna-platba-vs`, `-vs-bodka` | test only the guessing of a VS from `vs…`, `v.s.…` or the purpose, which we do not do |
| `csob-cz/`: `prichadzajuca-uhrada`, `hlavicka-bez-prazdneho-riadku`, `okamzita-uhrada`; `csob-sk/sepa-platba`; `tatrabanka/`: `odchadzajuca-platba-43`, `-mala-4`; `tatrabanka-cardpay/hmac-cardpay` | the same shape as `credit`, `credit-multiline-message`, `credit-instant`, `credit-sepa`, `debit-*`, `hmac-ok` |
| `csob-cz/`: `utok-adresa-medzery`, `utok-fantom-adresa`, `utok-ucet-v-sprave`; `csob-sk/`: `utok-banka-riadok`, `utok-fantom-sprava` | the same attack as `trap-forged-in-address`, `trap-account-in-message` and `trap-forged-in-message` with another space or line end |
| `viac-bez-zostatku-prazdny`, `viac-bez-zostatku-symbol`, `viac-transakcii-bez-zostatku` | several movements without a balance line: the text does not tell a real one from a forged one |
| `tatrabanka-statement/zasifrovany-vypis`, `vub/priklad.eml` | only the encrypted wrapper; what is inside has a sample |

## 5. Gaps

A format that the code or a document names and nobody shows. None of them may be listed as supported.

| Bank, format | What is known | Source |
| ------------ | ------------- | ------ |
| Equa bank | `na Váš účet … byla připsána částka ve výši … CZK`, sender `info@equabank.cz` | [regex](https://github.com/RikudouSage/CzechBankMailParser/blob/e2f1ebdced44f932391374177ed9d854cb239392/src/Providers/EquaBankProvider.ts) |
| Expobank | labels `Upozornění`, `Účet`, `Částka:`, `Účet protistrany:` | [labels](https://github.com/Filvanecek/bankparserimap/blob/6e66ebb62a48513a18d171eeb93f4f1f2ede126f/src/Banks/Expobank.php#L19-L54) |
| ČS before 2014 | a balance from `cic@csas.cz` | [template](https://github.com/towhans/bankparse/blob/00f03875c09a88692935ce35f7a7ee3b840fbb39/sorter/lib/Format/CS.pm#L53) |
| KB before 2014 | prose: `účetní zůstatek na běžném účtu číslo …`, credit card balance | [templates](https://github.com/towhans/bankparse/blob/00f03875c09a88692935ce35f7a7ee3b840fbb39/sorter/lib/Format/KB.pm#L70-L104) |
| Raiffeisenbank before 2014 | `stav účtu: … z: … na: … realizováno: …`, card | [templates](https://github.com/towhans/bankparse/blob/00f03875c09a88692935ce35f7a7ee3b840fbb39/sorter/lib/Format/Raiffeisen.pm#L56-L152) |
| UniCredit CZ, card | `číslo karty: … dne: … částka … CZK` | [template](https://github.com/towhans/bankparse/blob/00f03875c09a88692935ce35f7a7ee3b840fbb39/sorter/lib/Format/Unicredit.pm#L55) |
| ČSOB InternetBanking 24 | sender `administrator@tbs.csob.cz`, balance and card with cashback | [templates](https://github.com/towhans/bankparse/blob/00f03875c09a88692935ce35f7a7ee3b840fbb39/sorter/lib/Format/CSOB.pm#L134-L167) |
| mBank CZ before 2014 | `mBank: odchozí platba …` in a list; `Zůstatek na účtu: … k dispozici: …` | [templates](https://github.com/towhans/bankparse/blob/00f03875c09a88692935ce35f7a7ee3b840fbb39/sorter/lib/Format/MBank.pm#L56-L154) |
| KB, a sentence about a credit | `Na účet … byla připsána platba … Kč z účtu …. Datum: …`, placeholders in a test; no subject, no sender but the domain `kb.cz` | [test](https://github.com/Joey7500/Mobile-Finance-App/blob/75d8f431f2d2d4244edd5fcd7bb5c056efc784c6/core/domain/src/test/kotlin/io/github/joey7500/vaultflow/domain/ingest/PaymentDetailsParserTest.kt#L120) |
| Air Bank, blocked money released | not a movement, only in a test | [test](https://github.com/festappnet/banksync/blob/3ff8e102fee6245d50e74b619bad664036c9862b/src/email_classify.test.ts#L146) |
| Air Bank, account in EUR | a CZK text of the author with EUR written in | [test](https://github.com/vdovhanych/essential-invoice/blob/b25636ef9b658d68f0bb8d12b3c4fb52db195169/backend/src/services/bankParsers/airbank.test.ts#L79-L83) |
| Tatra banka, reference `QR-` and 32 hex digits | a pattern and documentation | [pattern](https://github.com/webiumsk/satflux/blob/d3fd9855c6846f7fc62f5281796ee78c128cd530/app/Services/Invoicing/BankImport/TatraBankSepaEvidenceParser.php#L94) |
| Tatra banka, "compact" b-mail | a synthetic text, no mail behind it | [parser](https://github.com/webiumsk/satflux/blob/d3fd9855c6846f7fc62f5281796ee78c128cd530/app/Services/Invoicing/BankImport/TatraBankEmailParser.php#L69) |
| Tatra banka, credit card mails | whole mails with invented values, no `real` one; what a refused card payment looks like is not shown | section 2 |
| UniCredit SK | FAPI writes that it reads only the format of the Czech branch, so the Slovak mail differs | [help](https://github.com/fapi-cz/help-content/blob/dad68ea81e1274ab7001f2ce12e8c75b8eeb14d9/content/articles/38-nastaveni-zasilani-e-mailu-o-prichozich-platbach-z-unicredit-bank.mdx?plain=1#L27) |
| KB SmartPay, statement for a merchant | an attachment from `noreply.e-Statement@kbsmartpay.cz`, only the sender is known | [code](https://github.com/marek-salava-abra/ntbdev/blob/8077a6cac35174691c610018bdb1a2255f818cb7/SIMON_FM_s.r.o._26837358/SimonFM/eu.abra.masa.simon.PT/lib.pas) |
| Tatra banka, encrypted card statement | the mail around the PGP block | [sample with a key nobody has](https://github.com/remp2020/crm-payments-module/blob/2a22d7ac313be95db44636a9f8a8cc3bf99a2fdb/docs/tatrabanka_statement.eml) |
| SLSP, statement mail | subject and a ZIP with `camt.053` | [code](https://github.com/igid26/slsp-parovanie-platieb/blob/5e40e87a97edcf9fa8e325f57a174fee54eb14fd/index.php#L25) |
| SLSP, plain notice | satflux has a parser that accepts any mail with `slsp` in the sender or the subject and says itself that it waits for a real one | [note](https://github.com/webiumsk/satflux/blob/d3fd9855c6846f7fc62f5281796ee78c128cd530/docs/development/SLSP_BANK_MAIL_FOUNDATION.md), [code](https://github.com/webiumsk/satflux/blob/d3fd9855c6846f7fc62f5281796ee78c128cd530/app/Services/Invoicing/BankImport/SlspBankEmailParser.php#L14) |
| VÚB, debit notice | only the credit is shown, `debetná` is a guess | [credit](https://github.com/mediahost/mt/blob/0df2712c53eda6afb507e655fd2330caaea4bec6/app/extensions/PaymentNotification/testMails/vub.txt) |
| VÚB, failed ePlatby | the word for a failure is not shown | [test](https://github.com/remp2020/crm-vub-eplatby-module/blob/dd4be9e77e86498bf89bb6e024f35c9694ea53a3/src/Tests/VubMailParserTest.php#L19) |
| Fio SK, Citfin, SLSP | asked for in an issue, nobody sent a mail | landsman [10](https://github.com/landsman/bank-java/issues/10), [21](https://github.com/landsman/bank-java/issues/21), [23](https://github.com/landsman/bank-java/issues/23) |
| Partners Banka | landsman writes that it sends no e-mail | [25](https://github.com/landsman/bank-java/issues/25) |
| 365.bank, Prima banka, Poštová banka, OTP, mBank SK, UniCredit SK, Max banka, Trinity Bank, J&T Banka, Zuno, Sberbank | no public code reads their mail | section 6 |

Looked for again in the second round of section 6 and still not shown by anybody:

- Slovakia: Prima banka, Fio, 365.bank and Poštová banka, UniCredit, mBank, Moja ČSOB, unencrypted SLSP, the VÚB debit, the English b-mail,
  its bare balance and unexecuted payment
- Czechia: Citfin, TRINITY, J&T, PPF, George Business, the UniCredit debit, a real MONETA debit, the balance of Fio by e-mail and its
  notice about a card, the outgoing payment of KB+

## 6. Queries

The number is the count of hits on 2026-12-26. GitHub gives an estimate of files for code search, and only the first 50 results of each query were
read. Words without quotes stand anywhere in the file. `imap` was added where the phrase alone gives translations of online shops.

**GitHub code, phrases:** `"bol zostatok Vasho uctu"` 68, `"bol zostatok Vášho účtu"` 0, `"zaúčtovaná suma"` 69, `"zauctovana suma"` 1, `"Zostatok na účte po zaúčtovaní"` 21, `"Zostatok na ucte po zauctovani"` 0, `"Na Váš účet" imap` 202, `"Na Vas ucet" imap` 1, `"příchozí úhrada" imap` 1, `"prichozi uhrada" imap` 0, `"Příjem na kontě"` 9, `"Prijem na konte"` 10, `"Výdaj na kontě"` 12, `"Nový zůstatek" imap` 3, `"Novy zustatek" imap` 0, `"byla zaúčtována" email` 16, `"byla zauctovana" email` 0, `"variabilny symbol" imap` 1, `"variabilný symbol" imap` 8, `"variabilní symbol" imap` 68, `"variabilni symbol" imap` 1, `"Kredit na ucte"` 12, `"Debet na ucte"` 8, `"avízo" imap` 54, `"avizo" imap banka` 111, `"imap_open" "variabil"` 23, `"disponibilny zostatok" "uctovny zostatok"` 44, `"Popis transakcie" "Referencia platitela"` 53, `"Informacia pre prijemcu"` 80, `"b-mail@tatrabanka.sk"` 27, `"obrat na účte" imap` 0, `"prijatá platba" "imap" "banka" language:PHP` 0, `"Zaúčtovaná platba" imap` 2, `"CEB Info"` 178, `"RES=OK" "ECDSA_KEY" "TIMESTAMP"` 11, `"bank-mails-parser"` 101, `"párování plateb" imap fio` 12, `"parovanie platieb" imap` 1, `"Debet na ucte" "zostatok"` 1, `"uveroveho ramca Vasej kreditnej karty"` 1, `"bol zostatok Vasho sporenia"` 2, `"se zvýšil o částku"` 23, `"byla připsána částka ve výši"` 3, `"Přišly peníze" "Účetní zůstatek"` 5, `"Pohyb na účtě" ` 16, `"právě proběhla transakce"` 5, `"Notifikace o změně na účtu"` 6, `"Přijali jsme platbu" "na Váš účet"` 11, `"Oznámení o platbách" "protiúčtu"` 0, `"dorazila platba ve výši"` 3, `"potvrzujeme platbu kartou"` 18, `"zauctovana transakce"` 0, `"zaúčtována transakce typu"` 31, `"Zůstatek na účtu po zaúčtování transakce"` 63, `"Uživatelský symbol" "Typ pohybu" "ID pokynu"` 10, `"Fio banka - new income on account"` 13, `"Fio banka - prijem na konte"` 10, `"Fio banka - příjem na účtu"` 12, `"Protiúčet" "Zpráva příjemci"` 8, `"mBank" "Zostatok" "imap" "variabil"` 0, `"Bezhotovostný vklad" "Vklady spolu"` 1, `"avízo o platbe"` 2, `"ČSOB Info 24"` 13, `"tatrabanka" "comfortpay" "imap"` 13, `"FioBankMail"` 5, `"parsovanie" "b-mail"` 0, `"parovani plateb" imap` 0, `"zrealizovaná kreditná transakcia"` 0, `"zrealizovaná debetná transakcia"` 0, `"nonstopbanking" "zrealizovan"` 5, `"Potvrzení přijetí platebního příkazu"` 2, `"Moje info - Avízo"` 15, `"Doplňujúce informácie" "Účet partnera"` 1, `"Platba kartou (nezaúčtováno)"` 4, `"mBank – Email Push"` 1, `"Prichozi platba z uc"` 0, `"Prichádzajúca platba" imap` 0.

**GitHub code, senders:** `"tatrabanka.sk" imap` 54, `"tatrabanka.sk" bmail` 126, `"vub.sk" imap` 61, `"nonstopbanking@vub.sk"` 6, `"slsp.sk" imap` 81, `"vypis@slsp.sk"` 1, `"csob.sk" imap` 35, `"AdminTBS@csob.sk"` 5, `"csob.cz" imap` 115, `"noreply@csob.cz"` 23, `"unicreditgroup.sk"` 8, `"unicreditgroup.cz" imap` 0, `"primabanka.sk" imap` 8, `"365.bank" imap` 15, `"postovabanka.sk" imap` 4, `"otpbanka.sk" imap` 4, `"mbank.sk" imap` 14, `"mbank.cz" imap` 51, `"kontakt@mbank.cz"` 0, `"fio.cz" imap` 261, `"automat@fio.cz"` 34, `"fio.sk" imap` 14, `"automat@fio.sk"` 0, `"kb.cz" imap` 121, `"csas.cz" imap` 106, `"rb.cz" imap` 158, `"info@rb.cz"` 65, `"moneta.cz" imap` 27, `"airbank.cz" imap` 51, `"info@airbank.cz"` 37, `"creditas.cz" imap` 9, `"equabank.cz" imap` 6, `"maxbanka.cz"` 1, `"zuno" imap` 19808, `"sberbank" imap "variabil"` 9, `"partnersbanka" imap` 6, `"trinitybank" imap` 75, `"jtbank" imap` 34, `"zmena zustatku" "info@rb.cz"` 0, `"info@kb.cz"` 2, `"info@creditas.cz"` 12, `"cic@csas.cz"` 0, `"automat@csas.cz"` 4, `"notification@csob.cz"` 10, `"onlinebanking@unicreditgroup.cz"` 0, `"kontakt@mbank.sk"` 0, `"vub.sk" "notifik" "imap"` 2, `"info@equabank.cz"` 0, `"infoservis@moneta.cz"` 8, `"ceskasporitelna@csas.cz"` 9, `"administrator@tbs.csob.cz"` 1, `"unicreditbank@unicreditgroup.cz"` 7, `"notifikacie@slsp.sk"` 1, `"primabanka.sk" "notifik"` 1, `"Moje info" "csob.cz"` 16. `zuno` is noise.

**GitHub issues and pull requests:** `"bol zostatok Vasho uctu"` 1, `"zaúčtovaná suma"` 1, `"Příjem na kontě"` 5, `"bankovní avízo"` 10, `"avízo" banka parser` 6, `"b-mail" tatra` 6, `tatrabanka mail parser` 8, `fio email platba parser` 4, `"Zůstatek na účtu po zaúčtování"` 0, `"se zvýšil o částku"` 3, `"dorazila platba"` 8, `mbank email notifikace parser` 0, `slsp notifikacia email` 0, `vub notifikacia email` 0, `"info@kb.cz"` 2, `"info@airbank.cz"` 3, `"automat@fio.cz"` 4, `"info@rb.cz"` 4.

**GitHub repositories:** `bank email parser czech` 3, `bank mails parser` 6, `tatrabanka` 20, `tatra banka` 19, `tatrabanka mail` 2, `bmail tatra` 0, `slsp` 194, `vub eplatby` 3, `csob avizo` 0, `fio banka email` 0, `fio mail platby` 0, `parovani plateb` 3, `párování plateb` 3, `parovanie platieb` 1, `bankovni aviza` 0, `bank notification email czech` 1, `airbank email` 0, `mbank email parser` 0, `raiffeisenbank email` 1, `moneta email` 4, `kb plus email` 2, `csas email platba` 0, `bankové notifikácie` 0, `whmcs fio` 0, `whmcs tatrabanka` 0, `prestashop fio platby` 0, `woocommerce fio platby` 0, `woocommerce parovanie platieb` 0, `opencart fio` 0, `imap platby` 0.

**grep.app** (the page shows at most ten): `bol zostatok Vasho uctu` 1, `bol zostatok Vášho účtu` 0, `zaúčtovaná suma` 1, `Zostatok na účte po zaúčtovaní` 0, `Na Váš účet` 10, `Príjem na účte` 0, `příchozí úhrada` 10, `Příchozí úhrada` 10, `Příjem na kontě` 2, `Výdaj na kontě` 6, `Prijem na konte` 1, `Nový zůstatek` 10, `byla zaúčtována` 1, `Kredit na ucte` 0, `Debet na ucte` 0, `variabilný symbol` 6, `Referencia platitela` 0, `Informacia pre prijemcu` 0, `se zvýšil o částku` 4, `Přišla platba` 0, `Odešla platba` 4, `Pohyb na účtě` 5, `Přišly peníze` 2, `Přijali jsme platbu` 0, `právě proběhla transakce` 1, `Notifikace o změně na účtu` 2, `tatrabanka.sk` 10, `vub.sk` 10, `slsp.sk` 10, `csob.sk` 10, `csob.cz` 10, `unicreditgroup.sk` 0, `unicreditgroup.cz` 3, `primabanka.sk` 1, `365.bank` 4, `postovabanka.sk` 2, `otpbanka.sk` 1, `mbank.sk` 9, `mbank.cz` 10, `fio.cz` 10, `fio.sk` 7, `kb.cz` 10, `csas.cz` 10, `rb.cz` 10, `moneta.cz` 10, `airbank.cz` 10, `creditas.cz` 6, `equabank.cz` 10, `maxbanka.cz` 0, `partnersbanka.cz` 0, `trinitybank.cz` 0, `jtbank` 10, `Moje info - Avízo` 3, `zrealizovaná kreditná transakcia` 0, `CEB Info` 2. The only programs among them are myinvoice and lists of domains.

**Registries**, the terms `bank email parser`, `bank mail parser`, `bank notification email`, `tatrabanka`, `tatra banka`, `slsp`, `vub banka`, `csob`, `fio bank`, `fio banka`, `airbank`, `unicredit email`, `raiffeisenbank`, `moneta bank`, `bmail`, `b-mail`, `parovani plateb`, `parovanie platieb`, `bankovni vypis`, `variabilni symbol`:

| Registry | Found |
| -------- | ----- |
| Packagist | `tomaj/bank-mails-parser`, `viptrust/bankimapparser`, `remp/crm-payments-module` |
| npm | `@rikudou/czech-bank-mail-parser`, `csob-email-parser`, `@festapp/banksync` |
| RubyGems, NuGet, pkg.go.dev, GitLab | nothing that reads a Slovak or Czech notice, only clients of bank APIs |
| PyPI | the search page needs JavaScript and there is no search API, so only names were tried: `tatrabanka`, `bmail-parser`, `bank-mails-parser`, `czech-bank-mail-parser`, `fio-email`, `csob-email-parser`, `slsp`, `vub`, `airbank`, `bank-email-parser`: none exists |

**sourcegraph.com:** four phrases, 0 hits, and the page reported that a part of its index was not available, so this says nothing. **Gists:** four phrases 0, `tatrabanka` 7,
none reads mail.

Looked at and left out, because they read no notice: programs for PDF statements of Raiffeisenbank (smcl/rbcz.py, Rohnicka89/Aneta-finance-dashboard,
crewship-ai/crewship, Ftelf/netprovider), [rednaxela1813/maildrop](https://github.com/rednaxela1813/maildrop/tree/2bcff1fddac549c74a9fced77373711ea41d4b9d) (sorts attachments of VÚB statements), OndrejKutil/budgeting_dashboard (screenshots of a phone),
[festappnet/festapp](https://github.com/festappnet/festapp/tree/4802dd4f65aa50ff220c4c9d5ef2592a7086800e) (its Fio and Air Bank texts use English labels made up by the author).

### Second round

Other phrases and other places, also 2026-12-26. New were the credit card mails of Tatra banka
(JohnMarkinson33), found through commit messages. The other hits are repositories listed above, or statutes, translations,
phishing pages and lists of domains.

**The repositories above:** 77 pinned commits were compared with the newest one. 71 are the same. festappnet/banksync, festappnet/festapp,
hearthlog/hearthlog-module-finance, msaidbilgehan/iplikci-nedim, radekhulan/myucto and webiumsk/satflux moved on,
none with a new mail or format.

**GitHub code:** `"primabanka.sk" "@primabanka.sk"` 7, `"info@primabanka.sk"` 6, `"@unicreditgroup.sk"` 7, `"Zmena zostatku na účte"` 1, `"Pohyb na účte" banka email` 1, `"pohyb na ucte" banka mail` 1, `"Prijatá platba" "variabilný symbol" subject` 4, `"pripísaná suma" email` 11, `"bola odpísaná" účet suma` 26, `"Zvýšenie zostatku" účet` 2, `"Zníženie zostatku" účet` 1, `"sa zvýšil o" účet EUR` 112, `"Fio banka" "Protiúčet" "Správa pre príjemcu"` 1, `"info@csob.sk"` 5, `"Upozornenie o zrealizovanej transakcii"` 3, `"nonstopbanking" debet` 1, `"Bezhotovostný výber" slsp` 1, `"notifikacie@slsp.sk" subject` 1, `"Vklady spolu" "Výbery spolu"` 48, `"citfin.cz" email parser` 5, `"@jtbank.cz"` 4, `"@jtbanka.sk"` 6, `"@ppfbanka.cz"` 4, `"kbinfo.cz"` 42, `"account balance" "b-mail@tatrabanka.sk"` 0, `"was increased by" tatrabanka` 0, `"Transaction description" "Payer reference" tatra` 0, `"Vasho uctu" "increased"` 0, `"Zostatok na ucte (ID"` 0, `"Stav uctu" "b-mail"` 0, `"finby" "CounterAccountName" "PaymentId" email` 1, `"trustpay" "CounterAccountName" "ResultCode" imap` 0, `"payments@comgate.cz"` 1, `"noreply@gopay.com"` 0, `"gopay" "Platba byla uhrazena" email obchodník` 0, `"info@barion.com" payment received` 0, `"noreply@payu" "Potwierdzenie" transakcja parser` 0, `"besteron" email "notifikácia" platba` 0, `"viamo" email "platba" parser` 0, `"bankovní e-mail" párování platba regex` 1, `"Vážený klient" "na Vašom účte" "zostatok"` 1, `"dovoľujeme si Vás informovať" účet suma platba email` 0, `"na Vašom účte bola"` 2, `"Na účet bola pripísaná"` 2, `"z účtu bola odpísaná"` 0, `"prišla platba" účet email banka parser` 0, `"došlá platba" bmail` 19, `"parseBankEmail"` 211, `"bank_email" "tatra"` 17, `"BankMailParser" csob` 8, `"script.google.com" "variabilní symbol" GmailApp` 0, `GmailApp "airbank" platba` 0, `GmailApp "fio.cz" platba` 0, `GmailApp "tatrabanka"` 0, `GmailApp "variabilný symbol"` 0, `homeassistant imap "zůstatek" banka template` 0, `"imap_content" "zůstatek"` 0, `"imap_content" "zostatok"` 0, `n8n "tatrabanka" email` 20, `n8n "fio" "avízo" email platba` 0, `"moneta" "Odešly peníze" email` 7, `"unicredit" "Avízo" "Příchozí platba" email parser` 0, `"trinity bank" email notifikace pohyb` 0, `"platba bola zamietnutá" b-mail` 0, `"Debit on account" tatrabanka` 0, `"Credit on account" "tatrabanka"` 0, `"uhrada dlznej sumy na kreditnej karte"` 0, `"mesacna uzavierka" "kreditnej karty"` 0, `"uveroveho ramca Vasej kreditnej karty"` 1, `"na kartovom ucte" tatra` 0, `"Debet na ucte" extension:eml` 0, `"tatrabanka" extension:eml` 5, `"csob.sk" extension:eml` 2, `"slsp.sk" extension:eml` 0, `"moneta.cz" extension:eml` 2, `"fio.cz" extension:eml` 11, `"unicredit" extension:eml platba` 0, `"kb.cz" extension:eml` 4, `"Dobrý deň" "na účet" "prišlo" "EUR" "Variabilný symbol"` 3, `"Z účtu odešlo"` 5, `"bankové avízo"` 0, `"bankovní notifikace" imap platba` 1, `"nebola zrealizovana" tatrabanka` 0, `"nezrealizovana platba" b-mail` 0, `"platobny prikaz nebol zrealizovany"` 0, `"notifikacie@primabanka.sk"` 0, `"noreply@primabanka.sk"` 0, `"@365.bank" notifikácia platba` 0, `"noreply@365.bank"` 0, `"info@365.bank"` 0, `"@postovabanka.sk" email` 0, `"notifikacie@postovabanka.sk"` 0, `"unicreditbank.sk" notifikácia parser` 0, `"zmena zostatku" banka email parser` 0, `"bola pripísaná platba"` 0, `"bola pripisana" ucet email` 0, `"zostatok účtu" "sa zvýšil"` 0, `"Príjem na konte"` 0, `"Výdaj na konte"` 0, `"Typ pohybu" "Správa pre príjemcu" fio` 0, `"Moja ČSOB" notifikácia email` 0, `"notification@csob.sk"` 0, `"noreply@csob.sk"` 0, `"debetná transakcia" vub` 0, `"debetna transakcia" vub` 0, `"George" "slsp.sk" notifikácia email parser` 0, `"@citfin.cz"` 0, `"@trinitybank.cz"` 0, `"George Business" email notifikace` 1, `"Vlastní notifikace" csas` 0, `"odchozí transakce" unicredit email` 0, `"Informace o pohybu na účtu"` 6, `"infoservis@moneta.cz" výdaj` 0, `"Odeslali jsme platbu" kb` 1, `"servis@kbinfo.cz"` 30, `"Fio banka - zůstatek na účtu"` 1, `"Fio banka - platba kartou"` 0, `"Reference plátce" email avízo` 0. `"card transaction" "b-mail"` failed twice on the side of GitHub.

**GitHub commits:** `b-mail tatrabanka` 1, `bmail parser` 40, `bankové avízo` 0, `avízo parser banka` 8, `zostatok účtu email` 1, `fio email parser` 3464, first page only.

**GitHub issues:** `"CounterAccountName" trustpay` 0, `"primabanka" email parser` 0, `"citfin" email` 1, `"365.bank" email notifikácia` 0, `"mbank.sk" email parser` 0.

| Place | Found |
| ----- | ----- |
| GitLab, Codeberg, RubyGems, NuGet, Maven, crates.io, WordPress plugins | only clients of bank APIs |
| grep.app | only myinvoice; about half of the phrases ended in an error or a limit, so they say nothing |
| sourcegraph.com | 12 phrases with no hit and a direct call that timed out, so it says nothing |
| Bitbucket, gists, Home Assistant forum | no public code search there, only web search: nothing |
| porada.sk, webtrh.cz, forum.nette.org, abclinuxu.cz, root.cz, modrykonik.sk, zive.cz, jakpsatweb.cz | web search only: no text of a mail; <https://webtrh.cz/41443-mbanka-php-parser> is seen only as a search result |
| zive.sk | not searched, the search tool cannot open it |
