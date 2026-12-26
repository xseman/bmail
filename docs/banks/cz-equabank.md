# Equa bank (cz-equabank)

| Fact           | Value                                                                                              |
| -------------- | -------------------------------------------------------------------------------------------------- |
| Country, codes | CZ, bank code 6100, BIC EQBKCZPP [1]                                                               |
| Service        | e-mail and SMS notices set in internet banking [2]                                                 |
| State          | ended: merged into Raiffeisenbank on 2022-01-01, the code was cancelled in 2023 [1]                |
| Senders        | `info@equabank.cz` [3]; the domain has no mail, SPF or DMARC records today [4]                     |
| Languages      | only Czech was found                                                                               |
| Checked        | 2026-12-26                                                                                         |

## Switching it on

No longer possible. Clients were moved to [Raiffeisenbank](cz-raiffeisenbank.md) and its notices [5].

## Formats

| Format id | Sent when | Body | Attachments | In use         | Evidence   | Sample |
| --------- | --------- | ---- | ----------- | -------------- | ---------- | ------ |
| `notice`  | credit    | text | unknown     | until 2022     | `inferred` | none here, see [3] |

### notice

Only one sentence is known, from the pattern of a parser [3]:

```
na Váš účet <digits> byla připsána částka ve výši <digits, dots, spaces> CZK
```

It fills `account` and `amount`. The parser finds no variable symbol. Its pattern allows a decimal dot, not a comma.

## Gaps

- The rest of the mail, the debit, the date and the symbols.
- Searched: the manual of 2011 in the web archive [6], which names no notice, the archived site, SuperFaktura, GitHub parsers.

## Sources

Read 2026-12-26.

1. `kody_bank_CR_zmeny.pdf` at <https://www.cnb.cz/cs/platebni-styk/ucty-kody-bank/>
2. a user's answer from 2018 at <https://www.banky.cz/stitky/pohyb-na-uctu/>, seen only as a search result
3. <https://github.com/RikudouSage/CzechBankMailParser/blob/e2f1ebdced44f932391374177ed9d854cb239392/src/Providers/EquaBankProvider.ts#L15>
4. DNS answers for `equabank.cz`
5. <https://podpora.redbit.cz/navod/parovani-plateb-raiffeisenbank/>
6. <https://web.archive.org/web/20110724175856/http://www.equabank.cz:80/admin/upload/fck/file/Dokumenty/Internetove%20bankovnictvi/EQ/1_11_Manual_pro%20Sluzby_primeho_bankovnictvi_v1_5_equa.pdf>
