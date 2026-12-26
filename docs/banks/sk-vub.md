# Všeobecná úverová banka, VÚB (sk-vub)

| Fact           | Value                                                                                                     |
| -------------- | --------------------------------------------------------------------------------------------------------- |
| Country, codes | SK, bank code 0200, BIC SUBASKBX [1]                                                                      |
| Service        | "Upozornenia"; the guide names a price only for SMS [2]                                                   |
| State          | shrinking: personal clients moved to VÚB Online Banking, which has no e-mail; businesses keep the older application, see below |
| Senders        | `vubedcmail@vub.sk`, `nonstopbanking@vub.sk` as ISPadmin lists them [3]; ePlatby [4] and the movement notice [10] from `nonstopbanking@vub.sk`; SPF `-all`, DMARC `p=reject`, no DKIM key under the selectors tried [5] |
| Languages      | Slovak or English for SMS in VÚB Banking [6]; the one movement notice found is in Slovak [10], the choice for e-mail is not documented                |
| Checked        | 2026-12-26                                                                                                |

## Switching it on

Internet banking → Nastavenia (or Môj profil) → Upozornenia → "Upozornenie o zrealizovanej transakcii" → Pridať → account →
Pridať e-mailovú adresu [2][7].

| Option                                               | Effect                                                    |
| ---------------------------------------------------- | --------------------------------------------------------- |
| Address                                              | several addresses; also phone numbers or the message box  |
| Kreditné transakcie od sumy, Debetné transakcie od sumy | direction and threshold; 0 reports everything          |

**The new VÚB Online Banking has no e-mail.** The bank answers: "Emailové notifikácie už nie sú v novom VÚB Online Bankingu podporované."
[11] Its manual offers "push alebo SMS notifikácie (prípadne obidve alebo žiadne)" [6]. The price list for persons valid from 2026-11-13
names push, the message box and SMS for electronic banking; one note still has free "SMS/e-mailové služby" for credit cards [12]. Redbit
writes that the new banking sends no mail about a movement and payments can be matched only with the original one [8].

| Client     | Application                                                                                                   |
| ---------- | ------------------------------------------------------------------------------------------------------------- |
| Personal   | most were to be moved by 2025-12-11 [13]                                                                      |
| Business   | "Podnikateľské financie sú naďalej dostupné v pôvodnej aplikácii" [11]; in 2026-09 they and "niektoré ďalšie špecifické skupiny" still stayed there, a separate application for them was in preparation [14] |

So `notice` can still reach a business. The end of the original application is not announced in any source found. The bank's page for
businesses describes the alerts in Nastavenia → Notifikácie, but names only push as the channel [15].

## Formats

| Format id     | Sent when                                      | Body    | Attachments                 | In use         | Evidence | Sample |
| ------------- | ---------------------------------------------- | ------- | --------------------------- | -------------- | -------- | ------ |
| `eplatby`     | an ePlatby payment succeeded or failed         | text without payment data | ZIP with a password, holding a text file | 2019 [4] | `real` | [`testdata/sk-vub/eplatby`](../../testdata/sk-vub/eplatby) |
| `eplatby` PGP | as above, the merchant chose PGP               | unknown | encrypted by GnuPG [9]      | contract of 2020 | none   | none, unsupported |
| `notice`      | "Upozornenie o zrealizovanej transakcii"       | text    | none                        | seen 2015 [10], offered in [2], today mostly to businesses | `real` for the credit | [`testdata/sk-vub/notice`](../../testdata/sk-vub/notice) |
| other alerts  | login, regular balance, balance change, refused payment, direct debit, card authorisation (debit, credit), credit card debt and instalment [2] | unknown | unknown | offered in [2] | none | none, unsupported |

### eplatby

```
Dátum:   11.12.2019
Na účet: SK0602000000003142860173
Suma:    13,37
Z účtu:  SK1002000000001984100526
VS:      2918700417
ŠS:      910
KS:      0308
Stav:    zrealizovaný
```

| Label     | Field                                                                     |
| --------- | ------------------------------------------------------------------------- |
| `Dátum`   | `date`, no time                                                           |
| `Na účet` | `account`                                                                 |
| `Suma`    | `amount`, **no currency is printed**                                      |
| `Z účtu`  | `counterpartyAccount`                                                     |
| `VS`, `ŠS`, `KS` | `vs`, `ss`, `ks`; mind the diacritics in `ŠS`                      |
| `Stav`    | `zrealizovaný` is `booked`; the wording for a failed payment is not known |

The contract says the mail comes "po každej zrealizovanej, alebo nezrealizovanej platbe", so a mail alone proves nothing: read `Stav` [9].
The password has at least 8 characters. The bank reserves the right to change the compression and the file format, with notice [9].

### notice

```
na účte SK1902000000001300000007 dňa 21.01.2015 o 18:21:17 bola zrealizovaná kreditná transakcia vo výške 281,00 EUR.

Použiteľný zostatok: 48 244,36 EUR.
Vlastné prostriedky: 13 244,36 EUR.

Doplňujúce informácie:
Účet partnera: SK4702000000001400000004
Variabilný symbol: 19001
Konštantný symbol:
Špecifický symbol:
Popis: Jana Vzorova
```

| Text                                           | Field                                                               |
| ---------------------------------------------- | ------------------------------------------------------------------- |
| `na účte …`                                    | `account`                                                           |
| `dňa … o …`                                    | `date`                                                              |
| `kreditná transakcia`                          | a credit, `booked`; the amount has no sign                          |
| `vo výške …`                                   | `amount`, `currency`                                                |
| `Použiteľný zostatok`                          | `availableBalance`, with the overdraft                              |
| `Vlastné prostriedky`                          | own funds, not in the model                                         |
| `Účet partnera`                                | `counterpartyAccount`                                               |
| `Variabilný symbol`, `Konštantný symbol`, `Špecifický symbol` | `vs`, `ks`, `ss`; the label stays when the value is empty |
| `Popis`                                        | `message`; in the sample it is the payer's name, the label does not say so |

Subject: `Upozornenie o zrealizovanej transakcii` [10].

## Gaps

- The debit of `notice`: `debetná transakcia` would be a guess. The only mail found is a credit from 2015 [10], so a newer text may differ.
  iDoklad, SuperFaktúra, KROS, Profit365, FAPI, Flowii, WEXBO and ISPadmin read the notice, none of them prints it. Also searched: porada.sk,
  web searches for the labels, vub.sk and app.vub.sk.
- The day when the original application ends for businesses, and whether the new one for them will send e-mail.
- Annex 2 of the ePlatby contract, which defines the file; contracts in the public register crz.gov.sk have only the terms for card acceptance.

## Sources

Read 2026-12-26.

1. <https://www.primabanka.sk/preview-file/prevodnik-identifikacnych-kodov-bank-18-5-2026-8255.pdf>
2. <https://app.vub.sk/source/files/ludia/pre-kazdy-den/elektronicke-bankovnictvo/internet-banking/navody-manualy/nastavenie-upozorneni.pdf>, no date
3. <https://wiki5.ispadmin.eu/cs/knowledge-base/fakturace-nastaveni-banka-email/>
4. <https://github.com/remp2020/crm-vub-eplatby-module/blob/dd4be9e77e86498bf89bb6e024f35c9694ea53a3/docs/vub.eml>
5. DNS answers for `vub.sk`
6. <https://web.archive.org/web/20240517170025/https://www.vub.sk/document/documents/VUB/VUB-Banking-manual-funkcie.pdf>
7. <https://napoveda.fapi.cz/article/39-nastaveni-zasilani-e-mailu-o-prichozich-platbach-z-vub-banky>, <https://pomoc.superfaktura.sk/automaticke-parovanie-uhrad-ako-si-nastavim-email-v-internet-bankingu/>
8. <https://podpora.redbit.cz/navod/parovani-plateb-vub/>, changed 2026-09-08
9. <https://app.vub.sk/source/files/firmy-podnikatelia/produkty-sluzby/elektronicke-bankovnictvo/eplatby/epay_zmluva.doc>, articles 9 and 10, last saved 2020-12-02
10. <https://github.com/mediahost/mt/blob/0df2712c53eda6afb507e655fd2330caaea4bec6/app/extensions/PaymentNotification/testMails/vub.txt>
11. <https://web.archive.org/web/20261101121521/https://www.vub.sk/ludia/elektronicke-bankovnictvo/vub-online-banking.html>, the questions; the live site refuses automated reading
12. <https://web.archive.org/web/20261114081557/https://www.vub.sk/document/documents/VUB/cennik/pre-obcanov/Cennik-FO-20261113---Accessibility-FINAL.pdf>
13. <https://touchit.sk/novu-apku-vub-ma-uz-80-klientov/823141/>
14. <https://touchit.sk/vub-vylepsuje-mobilne-bankovnictvo-prinasa-novy-dizajn-funkcie-aj-jednorazove-virtualne-karty/915963/>, 2026-09-21
15. <https://web.archive.org/web/20260719034637/https://www.vub.sk/en/firmy-a-podnikatelia/elektronicke-bankovnictvo/vub-mobil-banking-pre-podnikanie.html>
