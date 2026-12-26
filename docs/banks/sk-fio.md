# Fio banka, branch SK (sk-fio)

| Fact           | Value                                                                                        |
| -------------- | -------------------------------------------------------------------------------------------- |
| Country, codes | SK, bank code 8330, BIC FIOZSKBA [1]                                                         |
| Service        | notifications, free by app and e-mail, SMS by price list [2]                                 |
| State          | active                                                                                       |
| Senders        | the Slovak address was not seen, the Czech bank uses `automat@fio.cz`; `fio.sk` has SPF `-all` through `_spf.fio.cz`, DMARC `p=reject` with `sp=none` [3] |
| Languages      | not documented for the branch; its page is in Slovak and English [2][6]                      |
| Checked        | 2026-12-26                                                                                   |

## Switching it on

Nastavenia → SMS a e-mailové notifikácie → Pohyby → Pridať notifikáciu → "Správa pri každom pohybe" [4]. The bank's page now says
Nastavenia → Oznámenia, in the mobile app Moje Fio → Oznámenia [6]. An older guide has a tab "Hlásiče" with "Po každom pohybe" [5].

| Option                                     | Effect                                         |
| ------------------------------------------ | ---------------------------------------------- |
| Incoming, outgoing, all                    | direction                                      |
| Minimum amount, account, variable symbol   | only movements that match                      |
| Night                                      | nothing is sent between 0:00 and 8:00          |

Security notices come by push, or by e-mail to a client without the mobile app. Some system notices, such as a changed password, always come
by e-mail [6]. They are not movements.

## Formats

| Format id      | Sent when                                       | Body    | Attachments | In use       | Evidence | Sample |
| -------------- | ----------------------------------------------- | ------- | ----------- | ------------ | -------- | ------ |
| movement notice | immediately after a movement [2][4]            | unknown | unknown     | offered 2026 | none     | none, unsupported |
| card notice    | after a card payment, successful or not [2]     | unknown | unknown     | offered 2026 | none     | none, unsupported |
| balance, payment order, term deposit, security | as set [2]      | unknown | unknown     | offered 2026 | none     | none, unsupported |

The Czech bank and the Slovak branch share the notification page, word for word in their English versions. So the Slovak mail probably has the
layout of [cz-fio.md](cz-fio.md) with Slovak labels: `inferred`, do not write a parser from it.

## Gaps

- Text in Slovak. Fakturoid, iDoklad, SuperFaktúra, KROS, Profit365 and WEXBO support the bank, none prints the Slovak mail.
  The bank's page describes the kinds without an example, and its page of manuals has only the one for e-Broker [7].

## Sources

Read 2026-12-26.

1. <https://www.primabanka.sk/preview-file/prevodnik-identifikacnych-kodov-bank-18-5-2026-8255.pdf>
2. <https://www.fio.sk/bank-services/notifications>
3. DNS answers for `fio.sk`
4. <https://pomoc.superfaktura.sk/automaticke-parovanie-uhrad-ako-si-nastavim-email-v-internet-bankingu/>; <https://akademia.kros.sk/faq/ekonomika-a-podnikanie/nastavenie-e-mailovych-notifikacii-v-internet-bankingu/>
5. <https://www.idoklad.sk/blog/navod-nastavenie-parovania-bankovych-pohybov/>
6. <https://www.fio.sk/bankove-sluzby/oznamenia>
7. <https://www.fio.sk/o-nas/manualy-dokumenty-cenniky/manualy>
