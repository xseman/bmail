# OTP Banka Slovensko (sk-otp)

| Fact           | Value                                                                                        |
| -------------- | -------------------------------------------------------------------------------------------- |
| Country, codes | SK; the bank is no longer in the list of codes [1] and its old code was not looked up                  |
| Service        | "Notifikácie" in OTPdirekt, by SMS or e-mail [2]                                             |
| State          | ended: merged into ČSOB on 2021-10-01, clients moved to its systems in May 2022 [3], see [sk-csob.md](sk-csob.md) |
| Senders        | not found; `otpbanka.sk` no longer resolves [4]                                              |
| Languages      | the client chose the language of the notice [2]                                              |
| Checked        | 2026-12-26                                                                                   |

## Switching it on

OTPdirekt → Žiadosti → Notifikácie → E-mail notifikácie → Pridať [2][5].

| Option                                     | Effect                                                                      |
| ------------------------------------------ | --------------------------------------------------------------------------- |
| Transaction above an amount                | a notice "s detailmi transakcie"; 0 reports every movement                  |
| Card used above an amount                  | a notice at the use of the card                                             |
| Also the transaction after the card notice | **a second notice for the same payment**, usually 2 to 3 business days later |
| Balance above or below a limit, daily balance | the disposable balance, the regular one with the book balance too         |
| Refused payment, direct debit request      | separate notices                                                            |

## Formats

| Format id     | Sent when             | Body    | Attachments                                       | In use       | Evidence | Sample |
| ------------- | --------------------- | ------- | ------------------------------------------------- | ------------ | -------- | ------ |
| notices       | as set above          | unknown | unknown                                           | to 2021      | none     | none, unsupported |
| PDF statement | monthly for a current account [2] | unknown | PDF, a password could be set          | manual of 2020 | none   | none, unsupported |
| XML statement | corporate internet banking [2] | unknown | XML, encryption could be switched on     | manual of 2020 | none   | none, unsupported |

## Gaps

- Text and sender of every mail. Searched: the manual, SuperFaktúra, web searches.

## Sources

Read 2026-12-26.

1. <https://www.primabanka.sk/preview-file/prevodnik-identifikacnych-kodov-bank-18-5-2026-8255.pdf>
2. <https://web.archive.org/web/20210307121219/https://www.otpbanka.sk/data/usefulinfo/354/otp-uzivatelska-prirucka-ib-v12-122020.pdf>, page 27 and the chapters on statements
3. <https://www.teraz.sk/ekonomika/csob-migruje-klientov-otp-banky-oznamu/634957-clanok.html>, seen only as a search result
4. DNS answers for `otpbanka.sk`, also from dns.google
5. <https://pomoc.superfaktura.sk/automaticke-parovanie-uhrad-ako-si-nastavim-email-v-internet-bankingu/>, screenshot
