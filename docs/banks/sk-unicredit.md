# UniCredit Bank Czech Republic and Slovakia, branch SK (sk-unicredit)

| Fact           | Value                                                                                                    |
| -------------- | -------------------------------------------------------------------------------------------------------- |
| Country, codes | SK, bank code 1111, BIC UNCRSKBX [1]                                                                     |
| Service        | "Notifikácie" in Online Banking and BusinessNet, e-mail is free [2]; "Email Banking", paid [3]           |
| State          | active                                                                                                   |
| Senders        | the Slovak address was not found; `unicreditbank.sk` has no SPF, DMARC `p=reject`; `unicreditgroup.sk` SPF `-all`, DMARC `p=quarantine`; no DKIM key under the selectors tried [4] |
| Languages      | not documented                                                                                           |
| Checked        | 2026-12-26                                                                                               |

## Switching it on

| Application    | Path                                                                                                  |
| -------------- | ----------------------------------------------------------------------------------------------------- |
| Online Banking | Nastavenia → Notifikácie → account or card → outgoing only or every movement → e-mail or SMS [2]       |
| BusinessNet    | Notifikácie in the left column, then the same [2][5]                                                  |

Any address can be entered. One type of notice can be set several times with different addresses [5]. The bank reserves the right to
change the content of the notices [3].

## Formats

| Format id          | Sent when                                               | Body    | Attachments                         | In use       | Evidence | Sample |
| ------------------ | ------------------------------------------------------- | ------- | ----------------------------------- | ------------ | -------- | ------ |
| movement notice    | a payment is credited or debited; also once when an order is saved [3] | unknown | unknown               | offered 2026 | none     | none, unsupported |
| card notice        | at authorisation [3], so `pending`                      | unknown | unknown                             | offered 2026 | none     | none, unsupported |
| login, balance, term deposit, Multi Signature | as set [3]                   | unknown | unknown                             | offered      | none     | none, unsupported |
| Email Banking      | every business morning: movements of the previous day, opening and closing balance [3] | unknown | PDF, not encrypted, not numbered | offered | none | none, unsupported |

**The notices carry no variable symbol**, so KROS [6] and SuperFaktúra [7] do not support the bank. Bezúčto lists it as supported [8] and WEXBO
has a guide for it [9]; neither shows the mail.

## Gaps

- Text of any notice, and the sender. Searched: the bank's site, service overview, BusinessNet manual, the services above, web searches.
- ISPadmin lists only Czech senders (`@unicreditgroup.cz`); see [cz-unicredit.md](cz-unicredit.md) for the Czech part of the same bank.

## Sources

Read 2026-12-26.

1. <https://www.primabanka.sk/preview-file/prevodnik-identifikacnych-kodov-bank-18-5-2026-8255.pdf>
2. <https://www.unicreditbank.sk/sk/obcania/digital/notifikacie.html>
3. <https://www.unicreditbank.sk/content/dam/cee2020-pws-sk/sk-dokumenty/dokumenty-k-produktom/obcania/ucty/Prehlad-Sluzieb-a-parametrov.pdf>, created 2014-12-09 and still served
4. DNS answers for `unicreditbank.sk` and `unicreditgroup.sk`
5. `SK_Prirucka_BusinessNet_Professional.pdf` from unicreditbank.sk, chapter 11
6. <https://akademia.kros.sk/faq/ekonomika-a-podnikanie/nastavenie-e-mailovych-notifikacii-v-internet-bankingu/>
7. <https://pomoc.superfaktura.sk/automaticke-parovanie-uhrad-ako-si-nastavim-email-v-internet-bankingu/>
8. <https://www.bezucto.sk/help/banka-email-sync>
9. <https://wexbo.com/en/faq/bank/>
