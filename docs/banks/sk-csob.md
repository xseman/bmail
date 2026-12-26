# Československá obchodná banka, ČSOB SR (sk-csob)

| Fact           | Value                                                                                                      |
| -------------- | ---------------------------------------------------------------------------------------------------------- |
| Country, codes | SK, bank code 7500, BIC CEKOSKBX [1]                                                                       |
| Service        | "Notifikácie" in Moja ČSOB; until 2020 "Info 24", whose settings still sent by the terms of 2024 [2]; the terms of 2026 do not mention it [13] |
| State          | active; took over OTP Banka Slovensko on 2021-10-01 [3] and 365.bank on 2026-11-01 [4]                      |
| Senders        | `AdminTBS@csob.sk` [5][6]; SPF `-all`, DMARC `p=reject`, DKIM selectors `s1`, `s2` [7]                      |
| Languages      | the client chooses "jazyk správy" [8]; the service is in Slovak, selected functions also in English [13]    |
| Checked        | 2026-12-26                                                                                                 |

## Switching it on

| Application                     | Path                                                                                                          |
| ------------------------------- | ------------------------------------------------------------------------------------------------------------- |
| Moja ČSOB                       | Nastavenia → Notifikácie → product → e-mail and language; tabs Zostatok, Transakcie, Preposielanie výpisov [8] |
| Internet Banking 24, ended 2020 | Nastavenie → Info 24 → Pohyby a zostatky na účtoch → "Avízo o zaúčtovaní platby" → E-mail [8][9]              |
| BusinessBanking                 | notices for a debit card payment, a refused payment or direct debit, and a balance [10]; the list valid from 2026-07-30 says only "Nastavenie notifikácií" [15] |

| Option                                   | Effect                                                                 |
| ---------------------------------------- | ---------------------------------------------------------------------- |
| Address                                  | one per product, so one receiver only [8]                              |
| Pohyby na účte: pripísané, odpísané sumy od | thresholds; **card transactions are not included**, they have their own setting |
| Nezrealizované transakcie                | the e-mail replaces the paper notice                                   |
| Výpisy zasielané e-mailom šifrovať pomocou hesla | a password for statements (Info 24)                            |

Notices are not signed and not encrypted, the terms valid from 2026-07-01 say so: "SMS správy a avíza zasielané elektronickou poštou nie sú
elektronicky podpisované a šifrované." [13] The next edition, valid from 2027-02-01, keeps the sentence [14].

## Formats

| Format id     | Sent when                                      | Body                              | Attachments | In use       | Evidence | Sample |
| ------------- | ---------------------------------------------- | --------------------------------- | ----------- | ------------ | -------- | ------ |
| `info24`      | "Avízo o zaúčtovaní platby": a SEPA order was booked | text, Windows-1250, inside multipart/mixed | none seen | 2019 [5] | `real` | `testdata/sk-csob/info24` |
| Moja ČSOB notice | movement, card payment, balance, refused payment | unknown                       | unknown     | offered 2024 | none     | none, unsupported |
| other Info 24 notices | regular balance, balance reached, foreign payment, order entered, cash at a branch, order not executed [8] | unknown | unknown | offered in Info 24 | none | none, unsupported |
| statement     | forwarded by the setting in Notifikácie        | unknown                           | PDF or XML [15], encrypted with a password that the client sets [16] | offered 2026 [15] | none | none, unsupported |

### info24

Subject `ČSOB Info 24 - Avízo` [5]. The text from [5], values replaced:

```
dovoľujeme si Vám oznámiť, že dňa 6.9.2019 bola na účte SK43 7500 0000 0040 0000 0009 VZOR MEDIA, A.S. zaúčtovaná suma SEPA platobného príkazu:
suma:                    +1150,00 EUR
z účtu:                  SK29 7500 0000 0030 0000 0004
banka:                   CEKOSKBX
detaily platby:
názov protiúčtu:         VZOROVY JAN
referencia platiteľa:    /VS200000001/SS101/KS0308
informácia pre príjemcu: Kurz 2019



Zostatok na účte po zaúčtovaní sumy platobnej operácie: +14050,70 EUR
```

| Text                                | Field                                                              |
| ----------------------------------- | ------------------------------------------------------------------ |
| `dňa 6.9.2019`                      | `date`, no time                                                    |
| `na účte …`                         | `account` with spaces, then the holder's name                      |
| `suma`                              | `amount` with a sign, `currency`                                   |
| `z účtu`                            | `counterpartyAccount`; the label for a debit is not known          |
| `banka`                             | `counterpartyBank`                                                 |
| `názov protiúčtu`                   | `counterpartyName`                                                 |
| `referencia platiteľa`              | `reference`, `/VS…/SS…/KS…` to the symbols                         |
| `informácia pre príjemcu`           | `message`; the payer writes it, so text that looks like a label can stand here |
| `Zostatok na účte po zaúčtovaní …`  | `balance`                                                          |

`zaúčtovaná` means `booked`. Shorter copies of the text without the bank, the name and the balance are in [11].

## Gaps

- Any mail sent since Info 24 ended as a service in 2020. Fakturoid, iDoklad, KROS and SuperFaktúra read it, none prints it.
- A debit, a card payment, a foreign payment, the English text.
- The payment button ("Platobné tlačidlo"): its terms mention an implementation manual [12], the manual and any mail to the shop were not found.
- Former 365.bank clients keep their internet banking until the migration planned for 2027 [4]. The day is not published: the bank tells the
  client at least 15 days ahead. After it they use Moja ČSOB, with a new IBAN [17]. See [sk-none.md](sk-none.md).

## Sources

Read 2026-12-26.

1. <https://www.primabanka.sk/preview-file/prevodnik-identifikacnych-kodov-bank-18-5-2026-8255.pdf>
2. <https://www.csob.sk/documents/11005/1094949/OP_ELB_15022024-EN.pdf>, articles 72 and 82
3. <https://www.teraz.sk/ekonomika/csob-migruje-klientov-otp-banky-oznamu/634957-clanok.html>, seen only as a search result
4. <https://www.podnikajte.sk/osobne-financie/zlucenie-csob-365-bank-od-1-11-2026-co-sa-meni-pre-klientov>
5. <https://github.com/remp2020/crm-payments-module/blob/2a22d7ac313be95db44636a9f8a8cc3bf99a2fdb/docs/sk_csob.eml>, a whole mail of 2019-09-06
6. <https://wiki5.ispadmin.eu/cs/knowledge-base/fakturace-nastaveni-banka-email/>; <https://github.com/remp2020/crm-payments-module/blob/2a22d7ac313be95db44636a9f8a8cc3bf99a2fdb/src/Commands/SkCsobMailConfirmationCommand.php#L47>
7. DNS answers for `csob.sk`
8. <https://pomoc.superfaktura.sk/automaticke-parovanie-uhrad-ako-si-nastavim-email-v-internet-bankingu/>, screenshots of both applications; <https://akademia.kros.sk/app/uploads/2025/10/obr-7-banky.webp>
9. <https://www.idoklad.sk/blog/navod-nastavenie-parovania-bankovych-pohybov/>
10. <https://www.csob.sk/documents/11005/99131/zoznam-funkcionalit-sluzby-csob-businessbanking-07072025.pdf>
11. <https://github.com/tomaj/bank-mails-parser/blob/cc9a6ca87e88bb3eaf2beea2c809c99501dd491f/tests/fixtures/csob-sk/sepa-platba.txt>
12. <https://www.csob.sk/documents/11005/99131/OP_PT_01082017.pdf>
13. <https://www.csob.sk/documents/11005/1094949/OP_ELB_01072026.pdf>, articles 2 and 4, for natural persons
14. <https://www.csob.sk/documents/11005/1094949/OP_ELB_01022027.pdf>, article 4
15. <https://www.csob.sk/documents/11005/99131/Prehlad_funkcionalit_30072026.pdf>
16. <https://www.csob.sk/documents/11005/99131/technicke-parametre-a-specifikacia-fungovania-sluzieb-elektronickeho-bankovnictva-06062026-pdf.pdf>
17. <https://365.bank/media/pz3i1alx/pr%C3%ADloha-%C4%8D-5-k-op-pre-osobn%C3%BD-%C3%BA%C4%8Det-migra%C4%8Dn%C3%A9-ustanovenia.pdf>, articles I and II
