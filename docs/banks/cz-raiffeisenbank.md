# Raiffeisenbank (cz-raiffeisenbank)

| Fact           | Value                                                                                                  |
| -------------- | ------------------------------------------------------------------------------------------------------ |
| Country, codes | CZ, bank code 5500, BIC RZBCCZPP [1]                                                                   |
| Service        | "Informuj mě" [2]                                                                                      |
| State          | active; took over Equa bank on 2022-01-01, see [cz-equabank.md](cz-equabank.md)                        |
| Senders        | `info@rb.cz` [5]; SPF published, DMARC `p=reject`, DKIM selectors `default`, `rb`, `selector1`, `selector2` [6] |
| Languages      | only Czech was found                                                                                   |
| Checked        | 2026-12-26                                                                                             |

## Switching it on

Web banking → Nastavení → Upozornění Informuj mě → Nové upozornění → o pohybu na účtě [3]. The mobile app sets only push notices [4].

| Option            | Effect                                                                                              |
| ----------------- | --------------------------------------------------------------------------------------------------- |
| Direction, amount from and to, category | only movements that match; categories include card, cash, foreign, direct debit [3] |
| Včetně zůstatku   | adds the balance [3]                                                                                |
| Contact           | any new address can be entered [3][4]                                                               |
| Time              | at once, or only in a time window [3]                                                               |
| Advanced          | counter-account, VS [3]                                                                             |

Other notices: balance change, card transaction, payment not executed, payment to sign [7].

## Formats

| Format id     | Sent when                    | Body    | Attachments | In use       | Evidence | Sample |
| ------------- | ---------------------------- | ------- | ----------- | ------------ | -------- | ------ |
| `notice`      | movement on the account      | text    | none seen   | seen 2026    | `real`   | [`testdata/cz-raiffeisenbank/notice`](../../testdata/cz-raiffeisenbank/notice) |
| `notice-card` | card movement on the account | text    | none seen   | seen 2026    | `real`   | [`testdata/cz-raiffeisenbank/notice-card`](../../testdata/cz-raiffeisenbank/notice-card) |
| balance, failed payment, payment to sign | set separately [7] | unknown | unknown | offered 2026 | none | none, unsupported |
| statement     | basic, extra or MT940 series [7] | unknown | format chosen by the client [7] | offered 2026 | none for the mail | none, unsupported |
| payment confirmation | sent on request [7]    | unknown | PDF [7]     | offered 2026 | none     | none, unsupported |

### notice, notice-card

```
na účtě byla provedena následující odchozí karetní transakce:
Datum a čas
19. 08. 2026 04:41
Účet
1000000005/5500Firma Test s.r.o.
Debetní karta
123456XXXXXX7890
Částka v měně účtu
-1.234,56 CZK
Původní částka a měna
-49,99 EUR
Kurz
24,70
Kategorie pohybu
Platba kartou
Typ pohybu
Platba kartou
Konstantní symbol
1178
Detaily
DEMO SOFTWARE; PRAHA; CZE
Disponibilní zůstatek po pohybu
+98.765,43 CZK
```

The credit, without its first lines:

```
Na účet
1000000005/5500Firma Test s.r.o.
Částka v měně účtu
+1.234,56 CZK
Z účtu
2100000007/5500Plátce Demo s.r.o.
Variabilní symbol
2606001
Konstantní symbol
308
Zpráva pro příjemce
Faktura 2606001
```

A label and its value are on separate lines. In the text the account and the holder's name run together.

| Label                                     | Field                                                                                   |
| ----------------------------------------- | --------------------------------------------------------------------------------------- |
| `příchozí platba`, `odchozí platba`, `odchozí karetní transakce` | direction and kind                                         |
| `Datum a čas`                             | `date`; one card mail printed it three times in ISO form, `2026-10-20T14:23` [9]        |
| `Na účet`, `Z účtu`                       | on a credit `Na účet` is `account` and `Z účtu` the other side; on a debit the reverse  |
| `Účet`                                    | `account` on a card movement                                                            |
| `Debetní karta`                           | `card`                                                                                  |
| `Částka v měně účtu`                      | `amount`, `currency`; signed, a dot in thousands, a decimal comma                       |
| `Původní částka a měna`, `Kurz`           | `originalAmount`, `originalCurrency`; the rate is not in the model                      |
| `Typ pohybu`, `Kategorie pohybu`          | `description`                                                                           |
| `Variabilní symbol`, `Konstantní symbol`  | `vs`, `ks`; the line of a missing VS is left out [9]                                    |
| `Zpráva pro příjemce`                     | `message`; `Zpráva pro mne` is the client's own note and is not in the model [9]        |
| `Detaily`                                 | merchant, `counterpartyName`                                                            |
| `Disponibilní zůstatek po pohybu`         | `availableBalance`                                                                      |

Subject seen: `Pohyb na účtě` [5].

## Gaps

- Whether a card notice can report a hold. The text says that the transaction "byla provedena" on the account and gives the balance after the
  movement, so the samples read it as `booked`; no source confirms it.
- Specific symbol, foreign payment, the notice without a balance. In 2010 a user wrote that the text could be edited by the client [8];
  no such setting was found today.
- The corporate manual shows the settings and no mail [7].
- Searched: bank help, corporate manual, Fakturoid, iDoklad, FAPI, Redbit, Webtrh, GitHub parsers.

## Sources

Read 2026-12-26.

1. <https://www.cnb.cz/cs/platebni-styk/ucty-kody-bank/>
2. <https://www.rb.cz/osobni/ucty/sluzby-k-uctum/informuj-me>
3. <https://www.fakturoid.cz/podpora/parovani/rb>
4. <https://podpora.redbit.cz/navod/parovani-plateb-raiffeisenbank/>
5. <https://github.com/radekhulan/myinvoice/blob/7f21325a606f70a224884589092cd10e50781c5d/api/tests/Unit/Bank/RaiffeisenbankEmailNoticeParserTest.php#L16-L150>
6. DNS answers for `rb.cz`
7. <https://www.rb.cz/attachments/Corp/uzivatelska-prirucka-ib-corp.pdf>, version 2.2 of 2026-09-23, chapter 10.4 and the parts on statements
8. <https://webtrh.cz/diskuse/bankovni-api/>
9. <https://github.com/radekhulan/myucto/issues/234>
