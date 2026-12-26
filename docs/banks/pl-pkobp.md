# PKO Bank Polski (pl-pkobp)

| Fact      | Value                                                                                                       |
| --------- | ----------------------------------------------------------------------------------------------------------- |
| Country   | PL                                                                                                          |
| Service   | "Powiadomienia dodatkowe" by SMS or e-mail; e-mail is free and comes right after the event [1]              |
| State     | active; e-mail notices exist since 2015 [3]                                                                 |
| Senders   | `powiadomienia@pkobp.pl` [5]; SPF `-all`, DMARC `p=reject` (`sp=quarantine`) [6]                            |
| Languages | Polish                                                                                                      |
| Checked   | 2026-12-26                                                                                                  |

## Switching it on

iPKO in a browser → Ustawienia → Twoje dane → Korespondencja i powiadomienia → Powiadomienia dodatkowe → three dots → Zarządzaj [1][2].
The client chooses SMS or e-mail and the kinds of notices. A limit of the amount can be set for some of them [1].

## Formats

| Format id | Sent when                        | Body | Attachments | In use                | Evidence   | Sample |
| --------- | -------------------------------- | ---- | ----------- | --------------------- | ---------- | ------ |
| `card`    | Uznanie konta, Obciążenie konta, Blokada kwoty pod transakcję BLIK | HTML | not shown | since 2026-12 | `real` [5] | [`testdata/pl-pkobp/card`](../../testdata/pl-pkobp/card) |
| `table`   | the same                         | HTML | not shown   | seen 2026-10, until 2026-12 | `real` [5] | [`testdata/pl-pkobp/table`](../../testdata/pl-pkobp/table) |
| Płatność kartą, Niezrealizowana transakcja | card payment, failed payment [1] | unknown | unknown | offered 2026 | none | none, unsupported |
| Zmiana salda na ujemne, reminders of future payments, loans, PIN, login, blocked account | chosen events without a new movement, or a loan instalment [1] | unknown | unknown | offered 2026 | none | none, unsupported |
| transfer confirmation of iPKO biznes | from `notifications@pkobp.pl` [4] | unknown | unknown | since 2024 | none | none, unsupported |

### card, table

Three mails, the greeting is the same:

```
Dzień dobry,
na Twoje konto 12..3456 wpłynęła kwota +35,50 PLN, w tym:
+35,50 PLN Przelew na telefon - odebrany, nadawca: EWA WISNIEWSKA , tytuł: ZA KINO
Stan konta po transakcji: +85,50 PLN

Twoje konto 12..3456 zostało obciążone kwotą -250,00 PLN, w tym:
-250,00 PLN Przelew z karty, odbiorca: Revolut**1234*
Stan konta po transakcji: +1 049,50 PLN

na koncie 12..3456 została utworzona blokada kwoty pod transakcję.
Kwota: 74,20 PLN
Płatność BLIK - internet
Stan konta po transakcji: +310,05 PLN
```

| Text                                             | Field                                                                          |
| ------------------------------------------------ | ------------------------------------------------------------------------------ |
| `konto 12..3456`                                 | `account`, only its ends                                                       |
| `wpłynęła kwota`, `zostało obciążone kwotą`      | `amount` with its sign; booked                                                 |
| words after the sum in the row below `w tym:`    | `description`                                                                  |
| `nadawca:`, `odbiorca:`                          | `counterpartyName`                                                             |
| `tytuł:`                                         | `message`; may be missing                                                      |
| `została utworzona blokada kwoty`                | pending debit; `Kwota` has no sign and the line below it is the `description`  |
| `Stan konta po transakcji`, `… po operacji`      | `balance`                                                                      |

`table` has a title above the greeting (`Uznanie konta`, `Obciążenie konta`, `Blokada kwoty na koncie – transakcja BLIK`) and writes
`Stan konta po operacji` for a movement. `card` has no title. Neither prints a date: take it from the `Date` header.

`w tym:` announces a list. Only one row was ever seen, so a mail with more rows, or with a row that differs from the sum, is an error.
A currency exchange has its rate and the other sum only inside `tytuł`.

## Gaps

- The sender is known only from [5]; the bank's pages on notices do not name it.
- Headers and subjects: the source shows only the body.
- More rows below `w tym:`, and the text of every unsupported kind. Searched the bank's pages [1] to [4] and GitHub, see
  [implementations](../research/implementations-world.md).

## Sources

Read 2026-12-26.

1. <https://www.pkobp.pl/klient-indywidualny/bankowosc-elektroniczna/powiadomienia-bank-sms-email-push>
2. <https://www.pkobp.pl/klient-indywidualny/bankowosc-elektroniczna/centrum-wsparcia-bankowosci-elektronicznej/korzystanie>
3. <https://bankomania.pkobp.pl/nowe-technologie/bankowosc-mobilna/zmiany-w-powiadomieniach-sms/>, 2015-02-19
4. <https://www.pkobp.pl/aktualnosci/bankowosc-elektroniczna/ipko-biznes-nowosc-automatyczne-potwierdzenie-przelewu-log>, 2024-01-25
5. <https://github.com/HolyWalley/money/blob/ea9ed40e635f42b176b827fc5954472d531f0432/src/lib/bank-import/pko.test.ts>, sender in <https://github.com/HolyWalley/money/blob/ea9ed40e635f42b176b827fc5954472d531f0432/shared/bank-notifications.ts#L12-L13>
6. DNS answers for `pkobp.pl`
