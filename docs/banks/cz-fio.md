# Fio banka (cz-fio)

| Fact           | Value                                                                                                     |
| -------------- | --------------------------------------------------------------------------------------------------------- |
| Country, codes | CZ, bank code 2010, BIC FIOBCZPP [1]                                                                      |
| Service        | "Oznámení" (user notifications), free by app and e-mail, SMS by price list [2]                            |
| State          | active                                                                                                    |
| Senders        | `automat@fio.cz` [5][10][12], news from `noreply@fio.cz` [12]; SPF `-all`, DMARC `p=reject` (`sp=none`), DKIM selector `20160512` [9][12] |
| Languages      | Czech, English [5]                                                                                        |
| Checked        | 2026-12-26                                                                                                |

## Switching it on

Internetbanking → Nastavení → Oznámení → Pohyby → Přidat [3], or Smartbanking → Moje Fio → Oznámení [2].

| Option               | Effect                                                                                  |
| -------------------- | --------------------------------------------------------------------------------------- |
| Direction            | Vše, Příchozí, Odchozí                                                                  |
| Amount, counter-account, VS | only movements that match                                                        |
| Informace v oznámení | one of three texts: `notice-short`, `notice-full`, `notice-balance`                     |
| Posílat online       | off: nothing is sent between 00:00 and 8:00                                             |
| E-mail               | any address, not only the contact one                                                   |

Fakturoid needs the second text (`notice-full`) [3]. The other notices are set separately [2][4]:

| Notice             | Sent when                                                                        |
| ------------------ | -------------------------------------------------------------------------------- |
| Zůstatky           | on chosen days, or when the balance goes above or below a limit                  |
| Pokyny             | a payment failed, or an order waits for a signature                              |
| Transakce kartou   | a card payment succeeded or failed, right after it; all, or only on the internet |
| Obnova termínovaného vkladu | a term deposit is renewed                                               |
| security and system | login, new message, change of the address or a limit; no movement               |

The bank widened the settings in August 2026 and wrote that some notices offer a choice of the text [13].

## Formats

| Format id        | Sent when                       | Body  | Attachments | In use          | Evidence    | Sample |
| ---------------- | ------------------------------- | ----- | ----------- | --------------- | ----------- | ------ |
| `notice-full`    | movement, second text           | text  | none seen   | seen 2025, 2026 | `published` [3], `real` [10][12]; `inferred` for the English debit [5] | [`testdata/cz-fio/notice-full`](../../testdata/cz-fio/notice-full) |
| `notice-short`   | movement, first text            | not shown | not shown | seen 2025      | `published` | [`testdata/cz-fio/notice-short`](../../testdata/cz-fio/notice-short) |
| `notice-balance` | movement, third text            | not shown | not shown | seen 2025      | `published` | [`testdata/cz-fio/notice-balance`](../../testdata/cz-fio/notice-balance) |
| `notice-legacy`  | movement                        | text  | none seen   | 2012 to 2026 at least | `real` | [`testdata/cz-fio/notice-legacy`](../../testdata/cz-fio/notice-legacy) |
| card, balance, payment order notices | set separately | unknown | unknown | offered 2026  | none        | none, unsupported |
| statement by e-mail | "Frekvence a předání výpisu" in the settings [4] | unknown | unknown | offered 2023 | none | none, unsupported |

### notice-full

```
zůstatek účtu 2000000018 se 11.10.2026 v 18:29 zvýšil o 1 000,00 CZK.

Další parametry
Typ pohybu: Okamžitá příchozí platba
Protistrana: 2100000007/0800 (vzorova jana)
ID pokynu: 10000000001
Konstantní symbol: 0
Uživatelský symbol: Vzorova Jana
Zpráva pro příjemce: batmobil / nahradni dily

Aktuální zůstatek: 12 345,67 CZK
```

| Czech                    | English                                | Field                                                              |
| ------------------------ | -------------------------------------- | ------------------------------------------------------------------ |
| `zůstatek účtu …`        | `the balance of account …`             | `account`, without the bank code                                   |
| `zvýšil o`, `snížil o`   | `has increased by`, `has decreased by` | sign of `amount`                                                   |
| `se 1.1.2025 v 14:20`    | `on 10/25/2026 at 10:37`               | `date`; English is month/day/year                                  |
| `10 000 CZK`, `10,00 CZK` | `CZK 1.00`, `EUR 5,000.00`            | `amount`, `currency`; decimals may be missing in Czech             |
| `Typ pohybu`             | `Transaction type`                     | `description`                                                      |
| `Protistrana`            | `Counterparty`                         | `counterpartyAccount`, name in brackets to `counterpartyName`      |
| `ID pokynu`              | `Instruction ID`                       | `bankReference`                                                    |
| `Variabilní symbol`, `Specifický symbol`, `Konstantní symbol` | `Variable symbol`, `Constant symbol` | `vs`, `ss`, `ks`; `0` means none |
| `Uživatelský symbol`     | not seen                               | the client's own note, not in the model                            |
| `Zpráva pro příjemce`    | `Message for beneficiary`              | `message`                                                          |
| `Aktuální zůstatek`      | `Current balance`                      | `balance`                                                          |

The English mail, posted by a user of an invoicing application with masked values [10], which are filled in here:

```
the balance of account 2000000018 has increased by CZK 1.00 on 10/25/2026 at 10:37.

Additional details
Transaction type: Credit transfers within the bank
Counterparty: 2100000007/2010 (Novák, Jan)
Instruction ID: 10000000006
Variable symbol: 123456
Message for beneficiary: Faktura 123456

Current balance: CZK 1,234.75
```

The same user gets English mails for some accounts and Czech for others. Lines without a value are left out.

Subjects: `Fio banka - příjem na účtu` [3], `Fio banka - výdaj na účtu` [12],
`Fio banka - new income on account` [10].

A card payment has `Typ pohybu: Platba kartou`, no `Protistrana` and VS `9133`, which is the bank's mark. The merchant, the day of the purchase
and an amount with a decimal dot stand only inside `Zpráva pro příjemce` [12].

### notice-short, notice-balance

```
Účet 2800000008 příjem 10 000 CZK dne 1.1.2025. Protistrana: 1000000005/2010, zůstatek: 1 000 000 CZK, typ: příchozí
Na účtu 2800000008 máte nový příjem 10 000 CZK, aktuální zůstatek 1 000 000 CZK
```

Both carry the subject `Nový příjem na účtu`. Neither has symbols, and the second has no date: take it from the `Date` header.

### notice-legacy

```
Příjem na kontě: 2000000018
Částka: 41 000,00
VS: 20260041
Zpráva příjemci: VZOROVA FIRMA S R O
Aktuální zůstatek: 12 345,00
Protiúčet: 2200000004/5500
SS:
KS: 0
```

| Label                              | Field                                                                   |
| ---------------------------------- | ----------------------------------------------------------------------- |
| `Příjem na kontě`, `Výdaj na kontě` | `account`; the label is the direction                                  |
| `Částka`                           | `amount`, **without a currency**: on a EUR account it is EUR [11], so CZK is only a guess |
| `VS`, `SS`, `KS`                   | `vs`, `ss`, `ks`; the label stays when the value is empty               |
| `Zpráva příjemci`                  | `message`, on a credit                                                  |
| `US`                               | the client's own note, on a debit                                       |
| `Aktuální zůstatek`, `Protiúčet`   | `balance`, `counterpartyAccount`                                        |

No date in the text. Subjects: `Fio banka - prijem na konte`, `Fio banka - vydaj na konte` [5][6].

## Gaps

- Debit wording of `notice-short` and `notice-balance`, and the line breaks of both: the only source is a picture of the preview.
- Text of card, balance and payment order notices; formats of a statement sent by e-mail. A mail after the change of August 2026 with a new
  text: none seen, the mail of October 2026 has the known one. Searched: bank help and its pictures, API manual [7], Fakturoid,
  iDoklad, FAPI, Redbit [8], SuperFaktura, GitHub parsers.
- For a foreign payment Fakturoid reads the reference from "Reference plátce" [3]; no mail with that label was found.

## Sources

Read 2026-12-26.

1. <https://www.cnb.cz/cs/platebni-styk/ucty-kody-bank/>
2. <https://www.fio.cz/bankovni-sluzby/oznameni>, English <https://www.fio.cz/bank-services/notifications>
3. <https://www.fakturoid.cz/podpora/parovani/fio>, picture of the three texts <https://cdnweb.fakturoid.cz/images/support/parovani/pairing-fio-4.png>
4. <https://pomoc.superfaktura.cz/automaticke-parovani-uhrad-jak-si-nastavim-e-mail-v-internet-bankingu/>, pictures of the settings from 2023
5. <https://github.com/radekhulan/myinvoice/blob/7f21325a606f70a224884589092cd10e50781c5d/api/tests/Unit/Bank/FioBankEmailNoticeParserTest.php#L16-L279>
6. <https://github.com/Progressbar/transactions/blob/25c292e25c2c037ee9ae13f62148169d746e5e88/lib/fio_bank_mail.rb#L40-L61>
7. <https://www.fio.cz/docs/cz/API_Bankovnictvi.pdf>, version 1.9 of 2025-10-16
8. <https://podpora.redbit.cz/navod/parovani-plateb-fio-banka/>
9. DNS answers for `fio.cz`; the selector is from [12]
10. <https://github.com/radekhulan/myinvoice/issues/291>
11. <https://github.com/radekhulan/myinvoice/issues/160>
12. <https://github.com/landsman/bank-java/blob/4e954b2570f88770eea570802cb7ef96ab781123/.docs/banks/cz/fio/README.md>, mails in <https://github.com/landsman/bank-java/tree/4e954b2570f88770eea570802cb7ef96ab781123/modules/bank-notifications/src/banks/cz/fio/fixtures/fio-cz>
13. <https://www.fio.cz/spolecnost-fio/media/tiskove-zpravy/328543-fio-banka-rozsiruje-moznosti-oznameni-k-uctu-klientum-prinaseji-vetsi-pohodli-i-bezpeci>
