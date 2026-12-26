# mBank (cz-mbank)

| Fact           | Value                                                                                                 |
| -------------- | ----------------------------------------------------------------------------------------------------- |
| Country, codes | CZ, bank code 6210, BIC BREXCZPP [1]                                                                  |
| Service        | "E-mail Push" and SMS notices [2]                                                                     |
| State          | active, a mail from November 2026 was read [7]; the terms and the price list of June 2026 do not name the service [9] |
| Senders        | `kontakt@mbank.cz` [7]; SPF `-all`, DMARC `p=quarantine`, no DKIM key under the selectors tried [6]; the mail has an S/MIME signature [7]. The bank confirms the address for all its automatic mails [8] |
| Languages      | only Czech was found; the rows have no diacritics, only names keep them                                         |
| Checked        | 2026-12-26                                                                                            |

## Switching it on

Internet banking → notification settings, one page for all accounts and cards; the settings of one account can be copied to others [2].

The bank announced the service in 2008: free, one summary the next morning between 6:00 and 8:00, in an HTML attachment [10], which
agrees with the mails read here. Today the price list has only SMS notices and the help only push notices [9], so it is not documented
whether a new client can switch it on.

No invoicing service can pair payments from this mail: Fakturoid says the format does not allow it [3], iDoklad and FAPI agree [4].

## Formats

| Format id     | Sent when                  | Body    | Attachments            | In use    | Evidence | Sample |
| ------------- | -------------------------- | ------- | ---------------------- | --------- | -------- | ------ |
| `daily-table` | once a day about 6:30, the events of the day before | a cover note without data | HTML `E-MAIL PUSH <date>.html` with a table, `smime.p7s` [7] | seen 2024 to 2026 | `real` rows in a frame rebuilt by the author | [`testdata/cz-mbank/daily-table`](../../testdata/cz-mbank/daily-table) |
| older rows    | once a day, one line per event | unknown | HTML with a table [5] | seen 2009 | `real`, the poster masked some values | none, unsupported |

### daily-table

The attachment says `E-mailová notifikace ze dne: 13.11.2026` and has two columns, `Čas operace (HH:MM)` and `Obsah informace`. The rows:

```
04:22 mBank: Potvrzeni o uspesnem prihlaseni Internetoveho bankovnictvi. Datum a hodina udalosti: 19-11-2026 04:22.
02:33 mBank: Trvaly prikaz /inkaso pro NAJEMNE 1000 -AVAL, castka 6829,00 CZK nebyl proveden. Pokus o provedeni platby budeme opakovat 3 dny.
12:53 mBank: Prichozi platba z uc. ...11111/0100 na uc. 10000005 castka 51980,00 CZK; AV:Vzor Jan...; Dostup.zust: 57655,39 CZK; Vlast.prostr: 52655,39 CZK.
14:36 mBank: Odch. okamzita platba pro ERA - HYPO, na ...22222/0300 castka 5500,00 CZK; z 10000005 dispo: 52155,39 CZK.
11:16 mBank: Prich. okamzita platba od, z ...33333/0600 castka 600,00 CZK; na uc. 10000005 ; dispo: 20728,71 CZK.
14:36 mBank: Z Vaseho uc. 10000005 odeslo: 550,00 CZK AV: MSPOŘENÍ; Dostup.zust:51605,39 CZK; Vlast.prostr: 46605,39 CZK.
09:05 mBank: Odchozi platba - Provedeno Inkaso/SIPO z uctu 10000005 na ucet ...44444/0300  castka: 337,00 CZK Dostup.zust:15640,88 CZK; Vlast.prostr: 10640,88 CZK.
10:00 mBank: Na Vas ucet 10000005 prislo: 665,00 CZK AV: Alza.cz /Prague; Dostup.zust: 35529,28 CZK; Vlast.prostr: 30529,28 CZK.
```

| Text                                                   | Field                                                                    |
| ------------------------------------------------------ | ------------------------------------------------------------------------ |
| `Prichozi platba`, `Prich. okamzita platba`, `prislo:` | a credit                                                                 |
| `Odchozi platba`, `Odch. okamzita platba`, `odeslo:`   | a debit                                                                  |
| `ze dne:` above the table, the first column            | `date`                                                                   |
| the number of eight digits                             | `account`                                                                |
| `...11111/0100`                                        | `counterpartyAccount`, the last five digits and the bank code            |
| `castka`, or the sum after `odeslo:`, `prislo:`        | `amount`, `currency`                                                     |
| `pro …`, `od …`                                        | `counterpartyName`; can be empty: `od, z`                                |
| `AV:`, or a bare text between `;`                      | `message`, also when it holds the merchant of a card payment             |
| `Dostup.zust:`, `dispo:`                               | `availableBalance`                                                       |
| `Vlast.prostr:`                                        | own funds, not in the model                                              |
| `nebyl proveden`                                       | status **`rejected`**; the bank tries again                              |

- The table also reports logins, which are not movements.
- Two equal payments in one minute are two rows that agree in everything, the balance included. They are two movements, not a duplicate.
- No symbols are printed in these rows.

The older rows, from a forum in 2009 [5], with other numbers:

```
09:10 mBank: Prichozi platba z uc. ...00018/2700 na uc. 00000005 castka ***,00 CZK; AV:**********.=...; Dostup.zust: ****,00 CZK
08:05 mBank: Odchozi platba z uc. 00000005 na uc. ...00018/0300 castka 3614,00 CZK; -; :
```

There VS and KS are printed only when the payer left no message [5].

## Gaps

- The original mail with its headers: subject (`mBank – Email Push`), HTML and rows are copied into a test [7]. Rows in another currency.
- Statement by e-mail: the bank says that it is encrypted with a password [8], no mail was found.
- The bank's page on its mails names a mark of a verified sender in Gmail and no S/MIME signature [8].
- Searched: mbank.cz (blog, terms, price list, security pages), Fakturoid, iDoklad, FAPI, Webtrh, GitHub parsers.

## Sources

Read 2026-12-26.

1. <https://www.cnb.cz/cs/platebni-styk/ucty-kody-bank/>
2. <https://www.mbank.cz/blog/post,228,novinky-v-internetovem-bankovnictvi.html>
3. <https://www.fakturoid.cz/podpora/automatizace/parovani-plateb-s-bankou>
4. <https://www.idoklad.cz/podpora/nastaveni-banka>, <https://napoveda.fapi.cz/>
5. <https://webtrh.cz/diskuse/mbanka-cz-php-parser/>
6. DNS answers for `mbank.cz`
7. <https://github.com/Hadatko/ha-banking/blob/b623d3d0302e1218f1668833368d6f9642e40e97/test/test_mbank.py#L23-L83>, sender in <https://github.com/Hadatko/ha-banking/blob/b623d3d0302e1218f1668833368d6f9642e40e97/custom_components/ha_bank_watch/mbank.py#L18>
8. <https://www.mbank.cz/o-nas/bezpecnost/banka/korespondence/>
9. <https://www.mbank.cz/informace-k-produktum/obchodni-podminky/> and <https://www.mbank.cz/informace-k-produktum/sazebnik/osobni-finance/>, both valid from 2026-06-01; <https://www.mbank.cz/osobni/mobilni-aplikace/funkce/notifikace/>
10. <https://cz.media.mbank.pl/37262-dalsi-novinka-mbank-notifikacni-sluzby-sms-a-e-mail-push>, 2008-04-30
