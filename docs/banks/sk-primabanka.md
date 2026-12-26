# Prima banka Slovensko (sk-primabanka)

| Fact           | Value                                                                                                     |
| -------------- | --------------------------------------------------------------------------------------------------------- |
| Country, codes | SK, bank code 5600, BIC KOMASK2X; also 3100, LUBASKBX, from the former Sberbank Slovensko [1]             |
| Service        | "E-mailová notifikácia"; before 2017-07-01 "E-mail banking" or "lubamail" [2][3]                          |
| State          | active; formerly Dexia banka; took over Sberbank Slovensko on 2017-08-01 [4]                               |
| Senders        | not found; SPF `-all`, DMARC `p=reject`, DKIM selector `mail`; the old `dexia.sk` still has its mail server at `primabanka.sk` [5] |
| Languages      | not documented                                                                                            |
| Checked        | 2026-12-26                                                                                                |

## Switching it on

Internet banking → Nastavenia → E-mailová notifikácia → account and address [6].

| Option                             | Effect                                                               |
| ---------------------------------- | -------------------------------------------------------------------- |
| E-mail o obratoch na účte          | a notice of movements                                                |
| E-mail o použití platobnej karty   | a notice of a card payment; the terms promise one for each automatically authorised card operation [2] |
| Denný zostatok na účte             | the balance as an attachment, with "heslo pre zabezpečenie prílohy"  |
| Denný výpis pohybov                | the movements of the day as an attachment, with its own password     |

By the terms valid from 2026-11-20 [2]:

- a notice is not sent for internal transactions, such as interest and fees; a card operation has its own notice
- delivery is not guaranteed, so **a missing notice does not mean a missing movement**
- the balances in the notice are informative, so its text does print a balance

## Formats

| Format id        | Sent when                  | Body    | Attachments                       | In use                  | Evidence | Sample |
| ---------------- | -------------------------- | ------- | --------------------------------- | ----------------------- | -------- | ------ |
| movement notice  | a movement on the account  | unknown | unknown                           | offered 2026 [2]        | none     | none, unsupported |
| card notice      | a card operation is authorised, so `pending` | unknown | unknown         | offered 2026 [2]        | none     | none, unsupported |
| daily balance    | daily                      | unknown | secured by a password, type unknown | screenshot of 2020 [6] | none    | none, unsupported |
| daily statement  | daily                      | unknown | secured by a password, type unknown | screenshot of 2020 [6] | none    | none, unsupported |
| statement        | by the contract            | unknown | secured by a password, type unknown | offered 2026 [2]    | none     | none, unsupported |

## Gaps

- Text and sender of every notice. SuperFaktúra, KROS, Bezúčto and WEXBO read the bank's mails, so a stable text exists; none prints it.
  Searched also: terms of 2017, 2025 and 2026, the bank's site, web searches for the option names.

## Sources

Read 2026-12-26.

1. <https://www.primabanka.sk/preview-file/prevodnik-identifikacnych-kodov-bank-18-5-2026-8255.pdf>
2. <https://www.primabanka.sk/preview-file/vkd_160_vop_20_11_2026-8515.pdf>, chapters 5.9 and 6.12
3. <https://www.primabanka.sk/preview-file/obchodne-podmienky-pre-poskytovanie-sluzieb-elektronickeho-bankovnictva-ucinne-od-1-7-2017-2405.pdf>, article 9
4. <https://www.primabanka.sk/o-banke/pre-investorov/pre-investorov-en>, seen only as a search result
5. DNS answers for `primabanka.sk` and `dexia.sk`
6. <https://pomoc.superfaktura.sk/automaticke-parovanie-uhrad-ako-si-nastavim-email-v-internet-bankingu/>, screenshot; <https://akademia.kros.sk/faq/ekonomika-a-podnikanie/nastavenie-e-mailovych-notifikacii-v-internet-bankingu/>
