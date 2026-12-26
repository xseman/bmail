# Sparkasse (de-sparkasse)

| Fact      | Value                                                                                                              |
| --------- | ------------------------------------------------------------------------------------------------------------------ |
| Country   | DE; one service for the savings banks, each has its own price list [1][3]                                          |
| Service   | "Kontowecker" by e-mail, SMS or push; setting it up is free, a message can cost by the price list [1]              |
| State     | active; terms from January 2025 [3]                                                                                |
| Senders   | `noreply@kontowecker.de`, name `Kontowecker` [4]; SPF `-all`, DMARC `p=reject` [5]                                 |
| Languages | German                                                                                                             |
| Checked   | 2026-12-26                                                                                                         |

## Switching it on

Online-Banking → the account → Kontowecker → Umsatzwecker → Wecker stellen. In the app: Profil → Kontowecker [2].
The e-mail address is kept in Service → Persönliche Einstellungen → Persönliche Daten and is confirmed with a TAN [1].

| Option of the Umsatzwecker | Effect                                       |
| -------------------------- | -------------------------------------------- |
| Amount                     | only movements from a chosen sum             |
| Direction                  | Geldeingänge, Geldausgänge or both           |
| Stichwörter                | only movements that contain a keyword        |
| Channel                    | e-mail, SMS or push                          |

The mail is not encrypted, so the bank cuts its content to what is necessary [3].

## Formats

| Format id      | Sent when                    | Body | Attachments | In use       | Evidence   | Sample |
| -------------- | ---------------------------- | ---- | ----------- | ------------ | ---------- | ------ |
| `umsatzwecker` | booked movements             | text | none seen   | seen 2026-08 | `real` [4] | [`testdata/de-sparkasse/umsatzwecker`](../../testdata/de-sparkasse/umsatzwecker) |
| Gehaltswecker, Überweisungswecker, Echtzeit-Überweisungswecker, Kartenwecker | salary, transfers, instant transfers, debit card [2] | unknown | unknown | offered 2026 | none | none, unsupported |
| Kreditkartenwecker | authorisations, refusals and other events of a card [2] | unknown | unknown | offered 2026 | none | none, unsupported |
| Kontostandswecker, Limitwecker, Dispowecker | the balance [2] | unknown | unknown | offered 2026 | none | none, unsupported |

The other weckers (securities, interest, budget, currency fee) are not about a movement of the account.

### umsatzwecker

```
Guten Tag,

auf dem Konto *1234 wurden folgende Umsätze verbucht:

Mustermann.: -1,00 EUR

Neuer Saldo: 614,93 EUR

Mit freundlichen Grüßen
Ihre Sparkasse
```

| Text                    | Field                                                            |
| ----------------------- | ---------------------------------------------------------------- |
| `Konto *1234`           | `account`, last four digits                                      |
| `Mustermann.`           | `counterpartyName`; the bank cuts it and ends it with a dot      |
| `-1,00 EUR`             | `amount` with its sign, `currency`; booked                       |
| `Neuer Saldo`           | `balance`                                                        |

Subject: `Ihr Umsatzwecker: 1 neuer Umsatz`. The text part is nested, `multipart/mixed` > `multipart/related` > `text/plain`,
quoted-printable in UTF-8 [4]. There is no date and no message: take the date from the `Date` header.

The words promise a list. A mail with more rows is refused, because a name with a line break could look like one.

## Gaps

- A credit and a mail with more movements: the source has one debit and only expects the others [4].
- The bank's pages do not name the sender. Searched [1] to [3] and the terms of the savings banks in Hannover and Marburg.
- Text of every other wecker. Searched GitHub, see [implementations](../research/implementations-world.md).

## Sources

Read 2026-12-26.

1. <https://www.sparkasse.de/pk/produkte/konten-und-karten/banking/online-services/kontowecker.html>
2. <https://www.berliner-sparkasse.de/de/home/service/kontowecker.html>
3. "Bedingungen des Kontoweckers", form 182 412.000, January 2025, copy of one savings bank: <https://www.sparkasse-wuppertal.de/content/dam/myif/spk-wuppertal/work/dokumente/pdf/vertragsbedingungen/nutzungsbedingungen-kontowecker.pdf>
4. <https://github.com/AswinManohar/personal_finance/blob/e64f1076655a2ac5d06c4f8c37b8124a55663c77/docs/superpowers/specs/2026-08-06-sparkasse-email-capture-design.md>, mail in <https://github.com/AswinManohar/personal_finance/blob/e64f1076655a2ac5d06c4f8c37b8124a55663c77/tests/frontend/sparkasseParser.test.ts>
5. DNS answers for `kontowecker.de`
