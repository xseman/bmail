# Is there a shared specification of the account-movement e-mail?

Checked 2026-12-26.

**None was found.** Every bank writes its own text. Two specifications come close:

- the Slovak Banking Association standardised a payment notification in 2025, but as an HTTPS request with JSON for incoming instant payments [1]
- ISO 20022 defines the content of a debit and credit notification, `camt.054`, but not an e-mail [2]

So the common model is assembled from `camt.054`, with the Slovak and Czech rules for symbols and account numbers. Confirmations that payment services send to merchants do have manuals, see [merchant-notices.md](merchant-notices.md).

## Searched sources

| Body | Searched | Result |
| ---- | -------- | ------ |
| SBA, Slovak Banking Association | standards on sbaonline.sk | No e-mail. Push Payment Notification 1.1 (2025-07-17, errata 2 of 2025-12-04) [1], payment symbols for SEPA [3], XML statement 3.1 [4], PAY by square [5] |
| ČBA, Czech Banking Association | cbaonline.cz, its page of XML formats [27], web search | No e-mail. The formats of the ISO release 2019, published 2026-07-15, cover orders, their status, direct debits and the statement `camt.053.001.08`. The mapping below was read from the older standard no. 25, version 2018 [6]; symbols and the card number are the same in the new one |
| NBS, National Bank of Slovakia | nbs.sk pages on IBAN and SEPA, decree 8/2009 | No notice. Account number and IBAN structure [7] |
| ČNB, Czech National Bank | cnb.cz: decree 169/2011, CERTIS rules, ABO-K, payment order notes | No notice. Account number [8], symbols [9][10] |
| EPC, European Payments Council | SCT customer-to-PSP guidelines 2025 [11], web search | No e-mail. The guidelines name ISO 20022 XML for statements and advice |
| ISO 20022 | `camt.052`, `.053`, `.054` through the Swiss [2] and Finnish [12] guides; iso20022.org code sets answered 403 | The message content is standard, delivery by e-mail is not part of it |
| SWIFT | web search for MT900 and MT910 by e-mail | No e-mail. `camt.054` replaces MT900 and MT910 [2] |
| W3C | web search | No bank notice. The closest are discontinued Web Payments HTTP messages [13] |
| IETF | drafts of the Structured Email (SML) working group [14] | JSON-LD in e-mail is a draft, `draft-ietf-sml-structured-email-06`. Its use cases name orders and invoices, no account movement [15] |
| schema.org | `MoneyTransfer`, `Invoice`, `BankAccount` | `MoneyTransfer` [16] exists. No bank was found that puts it in a mail |
| Gmail markup | list of supported types [17] | Orders, invoices, travel, parcels. No account movement |
| OFX | OFX 2.2, chapter 11.11 "E-Mail and Customer Notification" [18] | Messages inside the OFX protocol, fetched by the client, not internet mail |
| SEPAmail, France | web search; its documentation site failed on the TLS certificate | A secure messaging scheme between banks. No account-movement notice was found, but the norm itself was not read |

### The name b-mail

Tatra banka uses "b-mail" for its own service [19], and its price list defines it as notices for the client. A financial encyclopedia describes only that service [20]. Three web searches found no other bank with the name. Who introduced it and when was not found.

## Status

| ISO 20022 entry status | Meaning                    | Our `status` |
| ---------------------- | -------------------------- | ------------ |
| `BOOK`                 | booked                     | `booked`     |
| `PDNG`                 | pending                    | `pending`    |
| `INFO`                 | information only           | none, decide by the text: the Finnish guide allows it for unsuccessful transactions [12] |
| no entry               | refused: `RJCT` in `pain.002` [11] | `rejected` |

`camt.053` carries only `BOOK` in Slovakia [4] and Switzerland [2]; `camt.052` and `camt.054` may carry `PDNG` [2].

## Mapping

Shortcuts: `N` = `/Document/BkToCstmrDbtCdtNtfctn/Ntfctn`, `E` = `N/Ntry`, `T` = `E/NtryDtls/TxDtls`. The other side is `Dbtr*` on a credit and `Cdtr*` on a debit; the table shows a credit. MT940 follows the Czech ING description [21], `?nn` subfields of `:86:` follow Fio [22] for domestic payments and shift in foreign ones. GPC positions are of record 075 unless stated [23]. Labels come from the samples and bank documents listed below the table.

| Field | camt.054 | MT940 | GPC | Slovak | Czech | English |
| ----- | -------- | ----- | --- | ------ | ----- | ------- |
| `status` | `E/Sts/Cd`, in version 02 `E/Sts` | none, statement entries are booked | none | `zaúčtovaná`, `Stav: zrealizovaný`, `RES=` | `zaúčtovaná` | not seen |
| `amount` | `E/Amt`, sign from `E/CdtDbtInd` | `:61:` C or D and amount with a comma | 49-60 in hundredths, 61: 1 debit, 2 credit, 4 and 5 their reversals | `zvyseny o`, `suma` | `Částka`, `zvýšil o`, `snížil o` | `has increased by`, `has decreased by` |
| `currency` | `E/Amt/@Ccy` | `:60F:`, `:62F:` | 119-122, `0203` is CZK | after the amount | after the amount, `Kč` | before the amount |
| `originalAmount`, `originalCurrency` | `T/AmtDtls/InstdAmt/Amt` and its `@Ccy` | `:61:` line 2 `/OCMT/`, `?22` in foreign payments | none | not seen | `Původní částka a měna` | not seen |
| `date` | `E/BookgDt`; time in `T/RltdDts/TxDtTm` | `:61:` entry date MMDD | 123-128 DDMMYY, Fio calls it the due date; posting date of the statement in 074, 109-114 | `dňa` | `Dne`, `Datum zaúčtování` | `on` |
| `account` | `N/Acct/Id/IBAN` or `Othr/Id` | `:25:` | 4-19 | `na účte`, `Na účet` | `Účet` | `the balance of account` |
| `card` | SK: `T/CardTx/Card/PlainCardData/PAN`, masked with zeros [4]; CZ: `T/Refs/ChqNb`, masked with `x` [6] | none | none | `CC=` | not seen | not seen |
| `counterpartyAccount` | `T/RltdPties/DbtrAcct/Id/IBAN` | `:86:` `/CNTP/` 1st part, `?20` | 20-35 | `Ucet protistrany`, `Z účtu` | `Účet protistrany`, `Protistrana` | `Counterparty` |
| `counterpartyName` | `T/RltdPties/Dbtr/Pty/Nm`, in version 02 `Dbtr/Nm` | `:86:` `/CNTP/` 3rd part, `?32`-`?33` | 98-117, cut to 20 characters | `názov protiúčtu` | `Název protistrany` | in brackets after `Counterparty` |
| `counterpartyBank` | `T/RltdAgts/DbtrAgt/FinInstnId/BICFI`, in version 02 `BIC` | `:86:` `/CNTP/` 2nd part, `?21` in foreign payments | 74-77, bank code | in the account number | in the account number | in the account number |
| `vs` | SK: `T/Refs/EndToEndId` `/VS…`; CZ: `T/RmtInf/Strd/CdtrRefInf/Ref` `VS:…` | `?21` | 62-71 | `VS` | `Variabilní symbol` | `Variable symbol` |
| `ss` | as `vs`, `/SS…` or `SS:…` | `?22` | 82-91 | `ŠS`, `SS` | `Specifický symbol` | not seen |
| `ks` | as `vs`, `/KS…` or `KS:…` | `?23` | 78-81 | `KS` | `Konstantní symbol` | `Constant symbol` |
| `reference` | `T/Refs/EndToEndId`; ISO 11649 in `T/RmtInf/Strd/CdtrRefInf/Ref` | `:86:` `/EREF/` | none | `referencia platiteľa` | not seen | not seen |
| `bankReference` | `T/Refs/AcctSvcrRef` | `:61:` after `//` | 36-48, document number | `TID=` | `ID pokynu`, `Kód transakce` | `Instruction ID` |
| `message` | `T/RmtInf/Ustrd` | `:86:` `/REMI/`, `?28`-`?29` | none in 075; KB adds records 078 and 079 [24] | `informácia pre príjemcu` | `Zpráva pro příjemce` | `Message for beneficiary` |
| `description` | `E/AddtlNtryInf`, `T/AddtlTxInf`, code in `E/BkTxCd` | `:61:` type `Nxxx` | none | `Popis transakcie` | `Typ pohybu`, `transakce typu` | `Transaction type` |
| `balance` | none; `camt.052` and `.053`: `Bal` with `ITBD`, `CLBD` | `:62F:` | record 074, 61-74, sign in 75 | `uctovny zostatok` | `Zůstatek na účtu po zaúčtování transakce`, `Účetní zůstatek` | `Current balance` |
| `availableBalance` | none; `camt.053`: `Bal` with `CLAV` | `:64:` | none | `disponibilny zostatok` | `Disponibilní zůstatek`, `Dostupný zůstatek` | not seen |

`evidence`, `source`, `seen`, `notes` and `transactions` describe the sample, not the payment, and have no counterpart.

Labels: Slovak from [`testdata/sk-tatrabanka/bmail`](../../testdata/sk-tatrabanka/bmail), [`testdata/sk-vub/eplatby`](../../testdata/sk-vub/eplatby) and the [ČSOB SK fixture](https://github.com/tomaj/bank-mails-parser/blob/cc9a6ca87e88bb3eaf2beea2c809c99501dd491f/tests/fixtures/csob-sk/sepa-platba-diakritika.txt); Czech from the [ČSOB CZ fixture](https://github.com/tomaj/bank-mails-parser/blob/cc9a6ca87e88bb3eaf2beea2c809c99501dd491f/tests/fixtures/csob-cz/dosla-platba.txt) and `docs/banks/cz-airbank.md`, `cz-moneta.md`, `cz-raiffeisenbank.md`; `CC=` and `TID=` from the CardPay manual, see [merchant-notices.md](merchant-notices.md); Czech and English from `docs/banks/cz-fio.md`. "Not seen" means not seen in these.

A text without a date gives no `date`; the caller has the `Date` header. `bankReference` alone does not tell mails apart: a pending and a final mail about one payment can share it, see TatraPay `TOUT` and CardPay `CPA` in [merchant-notices.md](merchant-notices.md). Compare it together with `status` and the sign of `amount`.

## Left out of the model

| Not added | Why |
| --------- | --- |
| value date | No mail seen here prints one. Attachments do |
| reversal flag | The sign of `amount` says it |
| authorisation code, fee, exchange rate | No matching needs them |
| type code | `BkTxCd` is a national list, `description` keeps the bank's words |

## Payment symbols

| | Slovakia | Czechia |
| - | -------- | ------- |
| Defined by | SBA, additional optional service for SEPA credit transfers [3] | ČNB payment order notes [9], CERTIS attributes AT-17 to AT-19 [10] |
| Lengths | VS 10, SS 10, KS 4 digits | up to 10 digits each in the order notes; GPC has 4 for KS |
| Carrier | End-to-End Identification: `/VS…/SS…/KS…` | domestic payment fields; in `camt.053` a `Ref` per symbol: `VS:`, `SS:`, `KS:` [6] |
| Older carrier | none found | VS in `EndToEndId`, SS in `PmtInfId`, KS in `InstrId` [6] |
| KS required | optional part | not since 2004-03-01, with exceptions such as the state budget [25] |

Rules for the Slovak reference:

| Case | Rule |
| ---- | ---- |
| Order | VS, SS, KS [3] |
| Missing part | The label stays: `/VS012345/SS/KS0308` [3] |
| No reference | `NOTPROVIDED` [3] |
| Reading | Banks differ. The strictest pattern in [4] is `^/VS[0-9]{0,10}/SS[0-9]{0,10}/KS[0-9]{0,4}$`; the most liberal takes any subset in any order with text around it |
| Liberal reading | Labels are case-sensitive. A label that repeats or has no digit after it gives no symbol. A symbol ends at the first non-digit or at its length [4] |

A mail shows the shorter form in practice: `/VS212049000/KS0308` in the ČSOB SK fixture. The parser should read liberally and keep `reference` as printed.

- ISO 11649: `RF`, two check digits, up to 21 characters, 25 in total [26]. The standard is paid, this is from Wikipedia. It goes to `reference`, never to `vs`.
- PAY by square: VS 10, KS 4, SS 10 digits, or the originator's reference with 35 characters, not both [5].

## Account numbers

| | Rule |
| - | ---- |
| Parts | prefix up to 6 digits, number up to 10, bank code 4: `000000-0000000000/0000` [7][8] |
| Check | each part separately: weighted sum divisible by 11 |
| Weights, from the left | prefix `10 5 8 4 2 1`, number `6 3 7 9 10 5 8 4 2 1` |
| Czech extra | the number has at least two non-zero digits [8] |
| IBAN | country, 2 check digits, bank code 4, prefix 6, number 10: 24 characters, zero-padded [7][8] |
| IBAN check | move the first four characters to the end, letters to numbers (A = 10), remainder after division by 97 is 1 |

## Attachments

| Format | Specification | For one transaction | Go |
| ------ | ------------- | ------------------- | -- |
| `camt.053`, `.054` XML | SBA [4], ČBA [6] | `Ntry` and `TxDtls`; accept versions 02 and 08 | No established reader. `encoding/xml` with a few structs |
| MT940, MT942 | bank descriptions, such as ING [21] and Fio [22] | `:25:`, `:61:` with the `:86:` after it, `:62F:`; `:86:` differs by bank | [mmalcek/mt940](https://github.com/mmalcek/mt940), MIT, 1 star, 2024. Own parser |
| GPC (ABO) | Fio [23], KB [24] | record 074 for the account, 075 for the movement; Windows-1250. KB permutes the digits of the account | None found. Fixed columns, own parser. Cut columns before decoding |
| Fio CSV, JSON, OFX | Fio API [22] | named columns | `encoding/csv`, `encoding/json`. OFX: [aclindsa/ofxgo](https://github.com/aclindsa/ofxgo), GPL-2.0, so not for this library |
| PDF | none | text extraction, layout by bank | [ledongthuc/pdf](https://github.com/ledongthuc/pdf), BSD-3-Clause, active in 2026-12. Not worth it while the text of the mail has the data |
| ZIP with a password | bank contract | see VÚB in [merchant-notices.md](merchant-notices.md) | `archive/zip` cannot decrypt. [yeka/zip](https://github.com/yeka/zip), MIT, last push 2024-05 |
| PGP | bank contract | decrypt, then the inner file | [ProtonMail/go-crypto](https://github.com/ProtonMail/go-crypto), BSD-3-Clause, v1.5.2 of 2026-09 |

MIME and Windows-1250: `net/mail`, `mime/multipart` and `golang.org/x/text` are enough. Library data is from the GitHub API on 2026-12-26.

## Gaps

- ISO 20022 external code sets were not read at the source (403).
- ISO 11649 is paid and the SWIFT handbooks were not read; secondary sources are used.
- The date and author of the name "b-mail".

## Sources

All fetched 2026-12-26.

1. SBA, Standard for Push Payment Notification 1.1, errata 2: <https://www.sbaonline.sk/wp-content/uploads/2025/07/API_PushPaymentNotification_1_1_errata2.pdf>
2. SIX, Swiss Payment Standards 2026, Cash Management 2.3, chapters 2.3 and 4.3: <https://www.six-group.com/dam/download/banking-services/standardization/sps/ig-cash-management-sps-2026-en.pdf>
3. SBA, payment symbols: <https://www.sbaonline.sk/wp-content/uploads/2020/03/sepa-slovakia-payment-symbols.pdf>
4. SBA, XML statement 3.1, in force since 2025-04-01: <https://www.sbaonline.sk/wp-content/uploads/2020/03/XMLStatement_SK_v3.1_2025_final.docx>
5. SBA, PAY by square 1.2.0: <https://www.sbaonline.sk/wp-content/uploads/2020/03/bysquare-PAYspecifications-1.2.0.pdf>
6. ČBA, standard no. 25, version 2018, chapters 7.2 and 7.3: <https://www.cbaonline.cz/journal_files_storage/633-standard-xml-statement-cba-c-25-cz-v2018-ext-web.pdf>
7. NBS, decree 8/2009: <https://www.nbs.sk/_img/documents/_legislativa/_vestnik/opat8-09.pdf>
8. ČNB, decree 169/2011: <https://www.cnb.cz/export/sites/cnb/en/legislation/.galleries/decrees/decree_169_2011.pdf>
9. ČNB, notes to the payment order: <https://www.cnb.cz/export/sites/cnb/cs/platebni-styk/.galleries/sluzby_pro_klienty/download/Prikaz_k_uhrade_vysvetlivky.pdf>
10. ČNB, CERTIS rules, annex 9: <https://www.cnb.cz/export/sites/cnb/cs/platebni-styk/.galleries/certis/download/pravidla_CERTIS_priloha_09.pdf>
11. EPC132-08, 2025: <https://www.europeanpaymentscouncil.eu/sites/default/files/kb/file/2025-10/EPC132-08%20SCT%20C2PSP%20IG%202025%20V1.0.pdf>
12. Finance Finland, ISO 20022 reporting guide: <https://www.finanssiala.fi/wp-content/uploads/2021/03/ISO-20022-Transaction-Reporting-Guide-2020.pdf>
13. W3C, Web Payments HTTP Messages: <https://www.w3.org/TR/webpayments-http-messages/>
14. IETF SML documents: <https://datatracker.ietf.org/wg/sml/documents/>
15. IETF, structured email use cases, section 5.1: <https://datatracker.ietf.org/doc/draft-ietf-sml-structured-email-use-cases/>
16. schema.org: <https://schema.org/MoneyTransfer>
17. Gmail markup: <https://developers.google.com/workspace/gmail/markup/highlights>
18. OFX 2.2: <https://financialdataexchange.org/wp-content/uploads/2025/12/OFX-2.2.pdf>
19. Tatra banka, B-mail: <https://www.tatrabanka.sk/sk/personal/ucet-platby/internet-banking/b-mail/>
20. Finančný kompas, b-mail: <https://www.financnykompas.sk/clanok/b-mail>
21. ING, Structured MT940 and MT942, Czech Republic, 2025-01: <https://assets.ing.com/m/1e2d12da38586609/original/ING-Online-Czech-Republic-Annex-to-the-User-Manual.pdf>
22. Fio, API: <https://www.fio.cz/docs/cz/API_Bankovnictvi.pdf>
23. Fio, GPC: <https://www.fio.cz/docs/cz/struktura-gpc.pdf>
24. KB, ABO for Slovakia: <https://mojebanka.kb.cz/file/cs/bdsk_format_abo_sk.pdf>
25. Měšec: <https://www.mesec.cz/clanky/konec-konstantnich-symbolu/>
26. Wikipedia, Creditor Reference: <https://en.wikipedia.org/wiki/Creditor_Reference>
27. ČBA, XML formats between banks and clients: <https://www.cbaonline.cz/clanky/formaty-xml-pro-vzajemnou-komunikaci-bank-s-klienty>
