# Payment confirmations for merchants

Checked 2026-12-26. These mails are sent by a payment button or gateway to the shop, not by the account. Tatra banka and finby publish the full syntax; for the others the text comes from a mail or is missing.

A confirmation is `booked` only when the service says that the money was credited. An authorised card payment is `pending`.

| Service | Mail | Manual | Integrity | Evidence | Sample |
| ------- | ---- | ------ | --------- | -------- | ------ |
| Tatra banka CardPay | `NAME=value`, one line | 4.0 [1], 2009 [2] | HMAC-SHA256 and ECDSA; SHA1 with DES in 2009 | `published` | [`cardpay`](../../testdata/sk-tatrabanka/cardpay) |
| Tatra banka ComfortPay | the CardPay mail with `TRES`, `CID` | in the CardPay manual | as CardPay | `real` [3] | [`comfortpay`](../../testdata/sk-tatrabanka/comfortpay) |
| Tatra banka TatraPay | `NAME=value`, one line | 4.0 [4], 3.2 [5] | as CardPay | `published` | [`tatrapay`](../../testdata/sk-tatrabanka/tatrapay) |
| Tatra banka card settlement | PGP, a table inside | not found | PGP | `real` [6] | [`statement`](../../testdata/sk-tatrabanka/statement), decrypted |
| SLSP SporoPay | one line with semicolons | not found | SHA1 with 3DES | `real` [7] | [`sporopay`](../../testdata/sk-slsp/sporopay) |
| VÚB ePlatby | labels in a file, in a ZIP or PGP | annex not published | HMAC or PGP | `real` [8] | [`eplatby`](../../testdata/sk-vub/eplatby) |
| Comgate | text | page with a picture | none seen | `published` | [`cz-comgate`](../banks/cz-comgate.md) |
| finby, once TrustPay | JSON as text/plain | online [20] | HMAC-SHA256 | `published` | [`sk-trustpay`](../banks/sk-trustpay.md) |

## CardPay and ComfortPay

The mail goes to the address in the request parameter `REM`. It repeats the parameters of the return URL as `NAME=value`, separated by a space, in a fixed order; an empty one is left out with its name [1].

```
AMT CURR VS TXN RES AC TRES CID CC RC TID TIMESTAMP HMAC ECDSA_KEY ECDSA
```

| Parameter   | Meaning | Model |
| ----------- | ------- | ----- |
| `AMT`       | amount with a dot | `amount` |
| `CURR`      | ISO 4217 number: 978 EUR, 203 CZK, 840 USD, 826 GBP, 348 HUF, 985 PLN, 756 CHF, 208 DKK | `currency` |
| `VS`        | up to 10 digits; with `E2E=Y` in the request up to 35 characters, spaces included | `vs`, or `reference` when it is not a symbol |
| `TXN`       | `PA` pre-authorisation, `CPA` its completion, `SPA` its cancellation, `CB` refund | sign, see below |
| `RES`       | `OK`, `FAIL`; also `FAIL` when the customer cancels | `status` |
| `AC`        | authorisation code, only on success | none |
| `TRES`, `CID` | ComfortPay: result of the card registration and the card id | none |
| `CC`        | masked card number, only when the bank enables it; new in 4.0 | `card` |
| `RC`        | reason of a refusal | none |
| `TID`       | the bank's id; on `FAIL` only if the customer confirmed the payment | `bankReference` |
| `TIMESTAMP` | `DDMMYYYYHHMISS` in UTC, from the merchant's request | `date` |

Splitting on spaces breaks a `VS` with a space in it: split at the known names.

The mail about `CPA`, `SPA` and `CB` has another order and no currency: `AMT TID VS TXN RES ERROR_CODE TIMESTAMP HMAC ECDSA_KEY ECDSA`. It is not sent for error 10. In the 2016 edition it starts with `MID` [9].

| Mail | Transaction |
| ---- | ----------- |
| `RES=OK`, no `TXN`, `PA` or `CPA` | `pending` credit |
| `RES=OK`, `TXN=CB` | `pending` debit |
| `RES=OK`, `TXN=SPA` | none, a hold is released |
| `RES=FAIL` | `rejected` |

In the `CPA`, `SPA` and `CB` mails `TID` is the id of the original payment, sent only if the merchant's request had it. The completion or refund therefore has the same `bankReference` as the payment.

A ComfortPay mail [3]:

```
AMT=44.88 CURR=978 VS=4444255333 RES=OK AC=644311 TRES=OK CID=824452 CC=************1111 RC=00 TID=11224444 TIMESTAMP=26112016121631 HMAC=b76cb9dd… ECDSA_KEY=1 ECDSA=a5e75a2e…
```

`CC`, `RC` and `TXN` can be missing. A refused payment has neither `AC` nor `CID`, and without `TRES` too it looks the same as a refused CardPay.

ComfortPay has no manual of its own that could be found. A pre-authorisation made only to register the card is never settled [1], and the mail does not say that it is one.

### Signature since 2014

1. Join the values, without names and separators, in the order of the mail up to `TIMESTAMP`.
2. `HMAC` is HMAC-SHA256 of that string. The key is 64 bytes, given as 128 hex digits. The result is in lower-case hex.
3. `ECDSA` signs the same string followed by the `HMAC` value, with SHA-256; the signature is DER in hex.
4. The public key is the one with `KEY_ID` equal to `ECDSA_KEY` in <https://moja.tatrabanka.sk/e-commerce/ecdsa_keys.txt>. The list marks each key `VALID` or `REVOKED`.

ECDSA needs no secret, so a library can check it without the merchant's key.

The examples in the manuals were computed again. The key is the byte `78` repeated 64 times:

| Example | String | Result |
| ------- | ------ | ------ |
| TatraPay return URL [4] | `20.7897878945210OK4567816092014132529` | `20310658…686fe`, matches, use as a test vector |
| CardPay return URL, 2016 [9] | `20.7897878945210OK8324567801112014100000` | `9fbf5a7d…a6049`, matches, use as a test vector |
| The same in 4.0 [1], which prints another key | same | does not match, only the key was changed |
| Every example of a mail [1][4][9] | | does not match with either key |

### Signature in 2009

`VS=4325 RES=OK AC=YYYYYY SIGN=XXXXXXXXX`, by SMS the same after `TBEC ` [2]. No amount and no currency.

`SIGN`: join `VS`, `RES`, `AC`; SHA1; encrypt the first 8 bytes with DES and the 8-byte key; 16 upper-case hex digits [2].

## TatraPay

```
AMT CURR VS SS CS REF RES TID TIMESTAMP HMAC ECDSA_KEY ECDSA
```

The syntax and signature are those of CardPay [4]. The differences:

- `CS` is the constant symbol.
- `REF` replaces `VS`, `SS` and `CS`; it goes to `reference`.
- `RES=OK` means credited to the merchant's account, so it is `booked`.
- `RES=TOUT` means entered during a bank outage, result unknown: `pending`. A second mail brings `OK` or `FAIL`, so one payment gives two mails.
- `TID` is there for `OK` and `TOUT` and goes to `bankReference`.

In 2009: `VS=4325 RES=OK SIGN=XXXXXXXXX`, signed over `VS`, `SS`, `RES` [5]. That edition says only "processed correctly" for `OK`, so the sample is `pending`.

A mail without `TXN`, `AC` or `TRES` can be from either service. `SS`, `CS`, `REF` or `TOUT` mean TatraPay. A successful CardPay mail has `AC`.

## Card settlement in PGP

The bank mails an encrypted message; the only public text is a decrypted fixture [6]. It is a table with `|` and 21 columns, among them the settlement date, transaction date and time, terminal, masked card number, authorisation code, amount, currency, fee, type, variable symbol, account number and bank code.

```
Dátum zúčtovania|Dátum uzávierky POS|Dátum trans.|Čas trans.|Terminál ID|Číslo prevádzky|Názov prevádzky|Číslo karty|Autorizačný kód|Suma transakcie|Mena transakcie|Provízia|Kód-typ tran.|Typ trans.|Kód-pôvod trans.|Pôvod trans|Kód-typ karty|Typ karty|Variabilný symbol|Číslo učtu|Kód banky
20190315|20190314|20190314|85250|09000001|4|WWW.EXAMPLE.SK|************1234   |100001|13.37|EUR|0.08|1|Predaj|10|ON-US|11|VISA ELECTRON|4000000001|2600000003                    |1100
```

| Column | Model |
| ------ | ----- |
| `Dátum zúčtovania` | `date`, status `booked` |
| `Suma transakcie`, `Mena transakcie` | `amount`, `currency` |
| `Číslo karty` | `card` |
| `Typ trans.` | `description` |
| `Variabilný symbol` | `vs` |
| `Číslo učtu`, `Kód banky` | `account` |

- The time has no leading zeros: `85250` is 08:52:50.
- The fee is in its own column, so the amount is before the fee.
- The account number may be padded with spaces.

No specification was found. It needs the merchant's private key, so decryption belongs to the caller.

## SporoPay

From `vypis@slsp.sk`, subject `Informacia o realizacii platby`, `text/plain` [7]:

```
000000;0178451204;0900;12.00;EUR;9900120417;0000000123;OK;OK;<signature>
```

| Position | Name | Model |
| -------- | ---- | ----- |
| 1-3 | account prefix, number, bank code | `account` |
| 4, 5 | amount with a dot, currency | `amount`, `currency` |
| 6, 7 | variable and specific symbol, 10 digits | `vs`, `ss`; only zeros mean no symbol |
| 8 | `result`, the bank accepted the order | `NOK`: `rejected` |
| 9 | `real`, the payment was executed | `OK`: `booked`, `NOK`: `pending` |
| 10 | signature | none |

The names come from the return URL in a 2009 library [10] and a thesis [11], so the meaning of positions is `inferred`. The body has no date, so `date` is left out; the caller has the `Date` header.

For the return URL the signature is: join the values with `;`; SHA1; add four bytes `FF`; 3DES in CBC with a zero vector; base64, 32 characters [10][11]. The 16-byte key is used as K1, K2, K1. Which string is signed in the mail is not documented.

The thesis says that the confirmation is a ZIP with a password or PGP [11]; the mail from 2019 is plain. A movement notice of SLSP is another format and is not covered here.

## VÚB ePlatby

From `nonstopbanking@vub.sk`, subject `Informácia o realizácii prevodu za tovar č.ob. <order>`. The body says nothing about the payment, it is in `PPaymentTransfer1.txt` inside `out.zip` [8].

| Line | Model |
| ---- | ----- |
| `Dátum` | `date` |
| `Na účet` | `account` |
| `Suma`, decimal comma, no currency | `amount` |
| `Z účtu` | `counterpartyAccount` |
| `VS`, `ŠS`, `KS` | `vs`, `ss`, `ks` |
| `Stav` | `zrealizovaný`: `booked`. The word for a refusal was not found |
| `SIGN` | none |

The contract [12] states:

- a mail is sent after every executed and every refused payment (3.9)
- the merchant chooses HMAC or PGP for `SIGN` (3.8)
- the file is a ZIP with a password of at least 8 characters, or PGP (3.10)

The structure and the string for `SIGN` are in annex 2, which the published copy leaves out. In the sample `SIGN` has 64 hex digits, the length of HMAC-SHA256.

The published mail has lost its diacritics, a second public copy of the text has them [13]. The original encoding is unknown.

## Services without a usable mail

| Service | Found | Missing |
| ------- | ----- | ------- |
| VÚB card acceptance (eCard) | Statement by e-mail: HTML or XML, with VS only when daily, plain or with a password, ZIP or not [14] | field list, sample, a mail for one payment |
| UniCredit UniPlatba | Return URL with `RES` `OK` or `NO`, DES signature over `VS` and `RES` [10] | manual, any mail |
| ČSOB SK payment button | Unsigned return URL [11] | manual, any mail |
| ČSOB CZ gateway | [Public API documentation](https://github.com/csob/paymentgateway/wiki), result by API | no mail described |
| Poštová banka, Platba ONLINE | Confirmation by e-mail, optionally PGP [11] | text, manual |
| Poštová banka iTerminál, now SKPAY | Statement by e-mail in CSV, PDF or XML [15] | manual, field list |
| OTP Banka, OTPpay | Confirmation by e-mail, optionally encrypted [11] | text, manual |
| KB MojePlatba | Manual: result by redirect, signed with detached PKCS#7 [16] | no mail described |
| Fio card gateway | Manual: a mail for the cardholder only [17] | no mail for the merchant |
| Raiffeisenbank ePlatby | Page promises immediate notice [18] | manual, text |
| Česká spořitelna PLATBA 24, GP webpay | web search | nothing about a mail for the merchant |

### Payment gateways

"Sends" says whether a document promises the merchant a mail about a payment. None of these services shows its text.

| Service | Sends | What the document says |
| ------- | ----- | ---------------------- |
| GoPay | yes | E-shops → Change e-mail notifications: "Payment only" or "Everything", every state but `CREATED` [21]. ISPadmin reads such mail from `gopay@gopay.cz` [22] |
| PayU, Poland | yes | "email notifications on the change of transaction", by default to the address of the manager account [23] |
| Stripe | yes | "A successful payment is received", each user of the account switches it on [24] |
| VIAMO at Tatra banka | yes | the merchant learns the result by SMS, e-mail or a call to the server [25] |
| ThePay | unclear | "e-mail notifications to be sent to the specified e-mail addresses", for each project; the kinds are not named [26] |
| PayPal | unclear | the help only says where notification e-mails are chosen [27]; public parsers show lines of the mail, see [implementations-world.md](implementations-world.md) |
| Payout | unclear | see [sk-none.md](../banks/sk-none.md) |
| Barion | only errors | a mail when five calls to the shop's server failed [28] |
| 24-pay | not described | the result goes to the server by HTTP POST [29]; the questions and the page of functions name no mail for the merchant |
| Besteron | not described | terms [30], a public contract and the widget manual of 2018 |
| Pays | not described | a signed HTTP call; the only mails in the guide go to the payer [31] |

A successful payment at a gateway is not money in the bank. The gateway pays out later, in bulk, so such a mail is `pending`.
finby is the exception: with `ResultCode` 0 it says that the merchant's account at finby was credited.

ISPadmin also reads mail from `e-commerce@csas.cz` ("Platby kreditní kartou") and `t_rsdistrinfo01@slposta.sk` (Slovenská pošta) [22].
Nobody shows either of them.

The same information is offered over HTTPS by SLSP [19] and by the SBA standard in [standards.md](standards.md).

## Gaps

- The live tatrabanka.sk refuses automated downloads, so the manuals are archive copies. A newer edition may exist.
- Samples for `RES=TOUT`, `TXN=CB`, `real=NOK` and a refused CardPay or TatraPay: no manual prints such a mail. ComfortPay has samples with
  `RES=FAIL`, from [3].
- The text of the GoPay, PayU, Stripe, VIAMO and ThePay mail. Searched: their help and manuals, GitHub code search for their senders
  and fields (section 6 of [implementations-sk-cz.md](implementations-sk-cz.md)).
- finby prints an example but not the key it was signed with, so its signature could not be computed again.
- The files of terms on the site of 24-pay did not open as PDF, and the live site of Barion refuses automated reading.
- Searches of web.archive.org timed out for SporoPay and ComfortPay, so a manual there is not ruled out.

## Sources

All read 2026-12-26.

1. CardPay manual 4.0, archived 2024-06-29: <https://web.archive.org/web/20240629092135/https://www.tatrabanka.sk/cardpay/CardPay_technicka_prirucka_HMAC.pdf>
2. CardPay manual, 2009: <https://web.archive.org/web/20090710233651/http://www.tatrabanka.sk:80/cardpay/CardPay_technicka_prirucka.pdf>
3. tomaj/bank-mails-parser, CardPay fixtures: <https://github.com/tomaj/bank-mails-parser/tree/cc9a6ca87e88bb3eaf2beea2c809c99501dd491f/tests/fixtures/tatrabanka-cardpay>
4. TatraPay manual 4.0, archived 2017-06-26: <https://web.archive.org/web/20170626091541/http://www.tatrabanka.sk/tatrapay/TatraPay_technicka_prirucka_HMAC.pdf>
5. TatraPay manual 3.2, 2009: <https://web.archive.org/web/20090824050200/http://www.tatrabanka.sk:80/tatrapay/TatraPay_technicka_prirucka.pdf>
6. tomaj/bank-mails-parser, settlement fixtures: <https://github.com/tomaj/bank-mails-parser/tree/cc9a6ca87e88bb3eaf2beea2c809c99501dd491f/tests/fixtures/tatrabanka-statement>
7. SporoPay mail: <https://github.com/remp2020/crm-slsp-sporopay-module/blob/38cf938cfa507757f6fae863253f6a73d674f91d/docs/slsp.eml>
8. ePlatby mail: <https://github.com/remp2020/crm-vub-eplatby-module/blob/dd4be9e77e86498bf89bb6e024f35c9694ea53a3/docs/vub.eml>
9. CardPay manual, archived 2016-02-22: <https://web.archive.org/web/20160222064505/http://www.tatrabanka.sk:80/cardpay/CardPay_technicka_prirucka_HMAC.pdf>
10. tomaj/EPayment, PHP library: <https://github.com/tomaj/EPayment/tree/bc2cd0fdbb6a1c805b3c725bce284a1b35e68e34/EPaymentMerchant_PHP>
11. Thesis on online payments, Comenius University, 2009: <https://school.valdner.com/data/FM%20UK%20BA/Statnice/diplomovka/diplomova_praca-moznosti%20platby%20za%20tovar%20a%20sluzby%20v%20prostredi%20internetu.pdf>
12. ePlatby contract: <https://www.crz.gov.sk/data/att/2501688.pdf>
13. The same text with diacritics: <https://github.com/tomaj/bank-mails-parser/blob/cc9a6ca87e88bb3eaf2beea2c809c99501dd491f/tests/fixtures/vub/priklad-platby.txt>
14. VÚB card acceptance contract, annex 2: <https://www.crz.gov.sk/data/att/2234815_dokument1.pdf>
15. SKPAY terms, 8.4: <https://www.crz.gov.sk/data/att/4868675.pdf>
16. KB MojePlatba manual: <https://www.kb.cz/getmedia/df492362-9512-409f-b01d-f957962cf4e8/Implementacni_manual_MojePlatba.pdf>
17. Fio e-commerce manual: <https://www.fio.cz/docs/cz/ECOMM_uzivatelsky_manual.pdf>
18. Raiffeisenbank ePlatby: <https://www.rb.cz/en/corporate/transaction-banking/electronic-banking/eplatby-payments-for-ekonto>
19. SLSP Callback API: <https://cdn0.erstegroup.com/content/dam/sk/slsp/www_slsp_sk/documents/Business/callback-api-slovenska-sporitelna.pdf>
20. finby documentation, no date: <https://doc.finby.eu/>
21. GoPay help, 2026-11-03: <https://help.gopay.com/en/articles/16846877-how-do-i-set-up-e-mail-notifications-about-payments>
22. ISPadmin, supported senders, updated 2026-10-13: <https://wiki5.ispadmin.eu/cs/knowledge-base/fakturace-nastaveni-banka-email/>
23. PayU first steps, page 9, file of 2026-07-27: <https://poland.payu.com/wp-content/uploads/sites/14/2026/07/PayU_first_steps_en.pdf>
24. Stripe, "Receive email notifications": <https://docs.stripe.com/get-started/account/teams>
25. VIAMO for merchants, archived 2026-04-11: <https://web.archive.org/web/20260411033140/https://www.tatrabanka.sk/sk/business/ucty-platby/prijimanie-platieb/tatra-banka-viamo/>
26. ThePay help: <https://www.thepay.eu/en/email-notifications-1/>
27. PayPal help, archived 2026-08-23: <https://web.archive.org/web/20260823190214/https://www.paypal.com/us/cshelp/article/how-do-i-update-my-email-notification-preferences-help193>
28. Barion callback, archived 2026-01-22: <https://web.archive.org/web/20260122005429/https://docs.barion.com/Callback_mechanism>
29. 24-pay documentation: <https://docs.24-pay.sk/>
30. Besteron terms, file of 2024-10-30: <https://besteron.com/media/bprjqrci/vop_besteron-cs.pdf>
31. Pays implementation guide, file of 2019-03-29: <https://pays.cz/docs/implementation-guide-for-Pays.pdf>
