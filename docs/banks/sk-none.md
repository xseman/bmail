# Slovak banks without a known format

Every institution of the NBS register (valid to 2026-12-25 [1]) that has no document of its own, then banks from abroad and banks that
ended. Checked 2026-12-26. None of the formats here has a sample, so none is supported.

With a document: [Tatra banka](sk-tatrabanka.md), [VÚB](sk-vub.md), [Slovenská sporiteľňa](sk-slsp.md), [ČSOB](sk-csob.md),
[UniCredit](sk-unicredit.md), [Prima banka](sk-primabanka.md), [Fio](sk-fio.md), the payment institution
[TrustPay](sk-trustpay.md), and the ended [OTP](sk-otp.md) and
[Sberbank](sk-sberbank.md). Codes are from the list valid from 2026-05-18 [2].

## The bank sends a mail, nobody shows its text

| Code | Bank                        | What is known                                                                                                      | Source |
| ---- | --------------------------- | ------------------------------------------------------------------------------------------------------------------ | ------ |
| 8360 | mBank, branch               | one-off e-mail notice is free; only the contact address; KROS and SuperFaktúra refuse it because it has no VS, and it is a daily summary of the previous day. The terms and the price list valid from 2027-02-01 name only SMS notices; the monthly statement is an encrypted file in an e-mail | [3][4][5][31][32] |
| 8320 | J&T BANKA, branch           | internet banking → Účty → Detail účtu → Vlastnosti: balance at an interval, movement above an amount, SMS or e-mail; cards are set separately. On the evening of 2026-12-26, after the pages were read, the whole site was temporarily unavailable | [6][7] |
| 8100 | Komerční banka, branch      | Profibanka, tab "Oznámenie" of an online payment: e-mail to at most five addresses when the order is booked, refused, or stored for authorisation. Outgoing orders only; the terms valid from 2026-06-21 still offer it | [8][33] |
| 3000 | Slovenská záručná a rozvojová banka | iBanking → Notifikácie: change of balance, regular balance, "Notifikácia o pohybe na účte" with filters for the counterparty, amount, direction and symbols; to at most three phones or three e-mail addresses. The client can block hours of the day | [34][35] |
| 8130 | Citibank Europe, branch     | price list: notices of balances and movements by e-mail or SMS, 25 to 65 EUR a month by their number; the terms call it "notifikácia udalostí" | [36][37] |
| 6500 | 365.bank with Poštová banka | not in the register any more: merged into ČSOB on 2026-11-01, own internet banking until the migration to ČSOB, whose day is not published [38]. Monthly statement by e-mail, with a password; Poštová banka's price list of 2016 has "Bankou vyslaná e-mailová správa" for free and a statement by e-mail after each movement. 365.bank reports movements by push and has no SMS | [9][10][11][12][38] |

Bezúčto claims to read mails of 365.bank and Poštová banka [13]; its menu paths for other banks contradict two other services, so it is weak evidence.

## No e-mail notice found

| Code | Institution                                  | Reason                                                                                                | Source |
| ---- | -------------------------------------------- | ----------------------------------------------------------------------------------------------------- | ------ |
| 8120 | Penta Bank, until 2026 Privatbanka           | nothing found; `pentabank.com` and `privatbanka.sk` refuse automated reading, the archived home page of 2026-12-08 does not mention notices | [14][39] S |
| 8370 | Oberbank, branch                             | push notices for a movement, a balance and the mailbox; the portal terms name an e-mail only as a notice of a new document in the mailbox | [15][40] S |
| 8420 | BKS Bank, branch                             | the MyNet manual of 07.2025 mentions a notice only for the confirmation of a login; the terms of BKS Online Banking valid from 2026-12-01 have none | [16][41] S |
| 8450 | PKO BP, branch                               | iPKO biznes; nothing about movement notices on the branch's pages, in its terms or price list           | [17] S |
| 7300 | ING Bank, branch                             | no movement notice in the guide of InsideBusiness Payments; the price list valid from 2026-07-01 has a daily, weekly or monthly statement as an unencrypted PDF by e-mail. `ing.sk` did not answer | [42][43] |
| -    | Raiffeisen Bank International, Slovak Branch | two web searches found no page of the branch about accounts or notices. "Raiffeisen banka" is another thing, a branch of [Tatra banka](sk-tatrabanka.md) | [1] S |
| 8400 | COFIDIS, branch                              | consumer loans and purchases in instalments; neither the home page nor the help has a current account   | [18][44] |
| 7930 | Bausparkasse Wüstenrot, branch               | building society; its documents page has no notice of a movement, only SMS warnings of a storm          | [45]   |
| 5900 | Prvá stavebná sporiteľňa                     | building society; the terms of the portal Moja PSS let a client have information sent to agreed e-mail addresses, neither they nor the terms of the savings name a notice of a movement | [46][47] |

The register also has a representation of the EBRD, which keeps no accounts for clients [1].

The code list [2] also has institutions that are not banks in the register:

| Code | Institution                             | What is known                                                                                       | Source |
| ---- | --------------------------------------- | --------------------------------------------------------------------------------------------------- | ------ |
| 0720 | Národná banka Slovenska                 | central bank; its terms for the State Treasury have a daily statement by e-mail to one address, no notice of a single movement; terms for other clients were not read | [48] |
| 8160 | EXIMBANKA SR                            | export loans, guarantees and insurance; no account and no notice on its home page                    | [49]   |
| 8180 | Štátna pokladnica                       | accounts of public bodies; in the terms valid from 2027-01-01 the notices of received QR payments go to the Financial Directorate; none to the client by e-mail was found | [50] |
| 8191 | Centrálny depozitár cenných papierov SR | accounts of securities; no notice on its home page                                                   | [51]   |
| 9950 | Nexi Central Europe                     | card terminals by its name; `nexi.sk` and `nexigroup.com` did not answer, one web search found nothing | S      |
| 9952 | Trust Pay, today "finby"                | **sends a notice of every payment and prints an example**, see [sk-trustpay.md](sk-trustpay.md)      | -      |
| 9955 | Unifiedpost Payments, branch            | invoices and payments under the brand Banqup; no notice on its home page, one web search found nothing | [52] S |
| 9956 | Payout                                  | payment gateway; its questions mention "Payout emails" to the merchant and how to change the address, not what is in them. The client manual is known only from search results, the links lead to the home page now | [53] S |

`S`: a web search for the name with "notifikácia", "e-mail" and "internet banking". That is a weak negative: it says nothing about documents
behind a login.

## From abroad

| Service               | What is known                                                                                              | Source |
| --------------------- | ---------------------------------------------------------------------------------------------------------- | ------ |
| Revolut Bank UAB      | movements are reported by push. The sender of a payment can ask Revolut to mail the receiver (privacy notice, search result). Text not found | [19] |
| Wise Europe           | e-mail, push and inbox; the client chooses the channel by type, card spending included. Text not found      | [20]   |
| N26 Bank SE           | push; no e-mail notice of a movement found                                                                 | [21]   |

## Ended

| Bank           | What is known                                                                                                       | Source |
| -------------- | ------------------------------------------------------------------------------------------------------------------- | ------ |
| ZUNO BANK      | ended on 2017-06-02, taken over by Tatra banka. Monthly statement from `onlinebanking@zuno.sk`; movements only by the paid "SMS PLUS" | [22][23] |
| Dexia banka    | today Prima banka, see [sk-primabanka.md](sk-primabanka.md); "lubamail" is the old name of its e-mail service          | [24]   |
| Volksbank      | later Sberbank Slovensko, see [sk-sberbank.md](sk-sberbank.md)                                                       | -      |

## Services that read the notices

No service prints the text of a Slovak notice. Their lists show which banks send a mail worth reading.

| Service      | Banks                                                                    | Source |
| ------------ | ------------------------------------------------------------------------ | ------ |
| SuperFaktúra | Tatra, SLSP, VÚB, ČSOB, Fio, Prima, Raiffeisen; a forwarded mail is refused | [5] |
| KROS         | Tatra, VÚB, ČSOB, Fio, SLSP, Prima; not UniCredit, not mBank              | [4]    |
| iDoklad      | Tatra, VÚB, ČSOB, Fio, SLSP                                              | [25]   |
| Profit365    | Tatra, VÚB, SLSP, ČSOB, Fio                                              | [26]   |
| Fakturoid    | Tatra, ČSOB, Fio, SLSP                                                   | [27]   |
| WEXBO        | Tatra, VÚB, SLSP, Fio, Prima, mBank, KB; makes a template from the first mail of any other bank | [28] |
| ISPadmin     | lists senders: ČSOB, SLSP, Tatra, VÚB                                    | [29]   |
| BiznisWeb    | gateway mails of TatraPay, sent to the address in `REM`                  | [30]   |
| Billdu, MRP, Money S3, Pohoda, Shoptet, WHMCS | web searches found no guide for reading Slovak bank mails | S |
| WebSupport, živé.sk, jaknaweb | not searched by name; a general search for the text of a mail, porada.sk included, found nothing | S |

## Mail policy of the domains

DNS answers from 2026-12-26. DKIM: only guessed selectors were tried (`default`, `mail`, `mta`, `mx`, `smtp`, `google`,
`key1`, `dkim`, `dkim1`, `dkim2`, `selector1`, `selector2`, `s1`, `s2`, `k1`, `k2`, the years 2020 to 2026, `vub`, `slsp`, `csob`, `fio`, `fiobanka`), so an empty cell does not mean that the bank does not sign.

| Domain             | SPF    | DMARC                    | DKIM selectors                              |
| ------------------ | ------ | ------------------------ | ------------------------------------------- |
| `tatrabanka.sk`    | `-all` | `reject`                 | `mta`, `default`, `selector1`, `selector2`  |
| `raiffeisen.sk`    | `~all` | `reject`                 | `mta`, `default`, `selector1`, `selector2`  |
| `vub.sk`           | `-all` | `reject`                 |                                             |
| `slsp.sk`          | `-all` | `reject`                 | `default`, `selector1`, `selector2`         |
| `csob.sk`          | `-all` | `reject`                 | `s1`, `s2`                                  |
| `unicreditbank.sk` | none   | `reject`                 |                                             |
| `unicreditgroup.sk` | `-all` | `quarantine`            |                                             |
| `primabanka.sk`    | `-all` | `reject`                 | `mail`                                      |
| `365.bank`         | `-all` | `reject`                 |                                             |
| `postovabanka.sk`  | `-all` | none                     |                                             |
| `mbank.sk`         | `-all` | `quarantine`             |                                             |
| `fio.sk`           | `-all` | `reject`, `sp=none`      |                                             |
| `jtbanka.sk`       | `-all` | `quarantine`, `pct=95`   | `mail`                                      |
| `pentabank.com`    | `-all` | `quarantine`             | `mail`, `selector1`, `selector2`, `s1`      |
| `privatbanka.sk`   | `-all` | `none`                   | `mail`                                      |
| `bks.sk`           | `-all` | `none`                   | `default`                                   |
| `oberbank.sk`      | `-all` | `quarantine`             | `dkim`                                      |
| `ing.sk`           | `-all` | `reject`                 | `selector1`, `selector2`                    |
| `kb.sk`            | `-all` | `quarantine`             |                                             |
| `pkobp.pl`         | present | `reject`                |                                             |
| `cofidis.sk`, `wuestenrot.sk`, `pss.sk`, `szrb.sk` | `-all` | `quarantine` | not tried               |
| `zuno.eu`          | `-all`, sends no mail | -         |                                             |

## Sources

Read 2026-12-26.

1. <https://subjekty.nbs.sk/sk/>, data <https://subjekty.nbs.sk/sk/api/json>
2. <https://www.primabanka.sk/preview-file/prevodnik-identifikacnych-kodov-bank-18-5-2026-8255.pdf>
3. <https://www.mbank.sk/pdf-web/pad/dokument-s-informaciami-o-poplatkoch_mkonto.pdf>, seen only as a search result
4. <https://akademia.kros.sk/faq/ekonomika-a-podnikanie/nastavenie-e-mailovych-notifikacii-v-internet-bankingu/>
5. <https://pomoc.superfaktura.sk/automaticke-parovanie-uhrad-ako-si-nastavim-email-v-internet-bankingu/>, mBank in a comment of 2016; <https://www.superfaktura.sk/blog/automaticke-parovanie-platieb/>
6. <https://www.jtbanka.sk/uzitocne-informacie/manualy/internet-banking/nastavenia/nastavenie-sms-mail-notifikacii-k-beznemu-uctu.html>
7. <https://www.jtbanka.sk/uzitocne-informacie/manualy/internet-banking/nastavenia/nastavenie-sms-mail-notifikacii-k-platobnej-karte.html>
8. <https://www.kb.cz/getmedia/9ce9bebf-85af-4a5e-be8d-ffe8e4e9b934/kbsk_Profibanka_prirucka_sk.pdf>, page 80
9. <https://www.podnikajte.sk/osobne-financie/zlucenie-csob-365-bank-od-1-11-2026-co-sa-meni-pre-klientov>
10. <https://365.bank/media/xpbppdee/st_01_365_obchodne_podmienky_pre_osobne_ucty.pdf>
11. <https://www.postovabanka.sk/media/4qypvjmu/sadzobnik-poplatkov-pre-po-a-fo-podnikatelov-15-7-2016.pdf>
12. <https://365.bank/help/365-ucet/vypisy-notifikacie-a-potvrdenia/ako-budem-informovany-o-pohyboch-na-ucte-pride-mi-sms>, seen only as a search result
13. <https://www.bezucto.sk/help/banka-email-sync>
14. <https://www.teraz.sk/ekonomika/privatbanka-sa-meni-na-penta-bank-ras/963882-clanok.html>, seen only as a search result
15. <https://www.oberbank.sk/documents/416254/3672527/iebsk_app_pushalerts.pdf>
16. `Manuál pre MyNet 07.2025 SVK`, PDF on <https://www.bksbank.sk/>
17. <https://www.pkobp.pl/sk/pobocka-zahranicnej-banky/dokumenty>
18. <https://www.cofidis.sk/sk/index.html>
19. <https://web.archive.org/web/20250711210850/https://help.revolut.com/en-IE/help/profile-and-plan/profile-plan/notifications/how-do-i-manage-my-notifications/>
20. <https://wise.com/help/articles/2952327/how-do-i-manage-my-notifications>
21. <https://support.n26.com/en-eu/app-and-features/app/how-to-get-push-messages>
22. <https://web.archive.org/web/20111010024009/http://www.zuno.sk/pomoc/bezpecnost/e-maily-a-sms-ky/>, <https://web.archive.org/web/20101210055932/http://www.zuno.sk/pomoc/uzitocne-informacie/manualy/>
23. <https://spectator.sme.sk/business/c/zuno-ceases-trading-in-slovakia>, seen only as a search result
24. <https://www.primabanka.sk/preview-file/obchodne-podmienky-pre-poskytovanie-sluzieb-elektronickeho-bankovnictva-ucinne-od-1-7-2017-2405.pdf>, article 9.1
25. <https://www.idoklad.sk/blog/navod-nastavenie-parovania-bankovych-pohybov/>
26. <https://support.profit365.eu/firma/automaticke-parovanie-platieb-2/>
27. <https://www.fakturoid.cz/podpora/automatizace/parovani-plateb-s-bankou>
28. <https://wexbo.com/en/faq/bank/>
29. <https://wiki5.ispadmin.eu/cs/knowledge-base/fakturace-nastaveni-banka-email/>
30. <https://www.biznisweb.sk/a/164/e-platby-tatrapay-sporopay-e-platby-vub>
31. <https://www.mbank.sk/pomoc/dokumenty/>, the terms and the price list valid from 2027-02-01
32. <https://www.mbank.sk/pomoc/info/sluzby/internet-banking-faq.html>
33. <https://www.kb.cz/getmedia/ed2b5ede-11bf-472d-a4f1-866dda8c51f0/Podmienky-pre-poskytovanie-a-vyuzivanie-priameho-bankovnictva_20260621.pdf>, article 7
34. <https://www.szrb.sk/internet-banking/>, "Služby elektronického bankovníctva SZRB, a. s. od 1.1.2026", pages 27 to 30, and the questions, number 13
35. <https://www.szrb.sk/download/90949/>, terms of electronic banking, article 2.5
36. <https://www.citibank.com/icg/sa/emea/slovakia/assets/docs/Schedule_of_Charges_effective_from_09_10_2025.pdf>
37. <https://www.citibank.com/icg/sa/emea/slovakia/assets/docs/vop-cdpc-SK-v0924-1092024.pdf>
38. <https://365.bank/media/pz3i1alx/pr%C3%ADloha-%C4%8D-5-k-op-pre-osobn%C3%BD-%C3%BA%C4%8Det-migra%C4%8Dn%C3%A9-ustanovenia.pdf>
39. <https://web.archive.org/web/20261208154343/https://www.pentabank.sk/>
40. `f_fsk_portal_agb.pdf` on <https://www.oberbank.sk/obchodne-podmienky>, article 11.3
41. <https://www.bksbank.sk/footer/obchodne-podmienky>
42. <https://assets.ing.com/m/2be0842b85918a84/original/InsideBusiness-Payments-SK.pdf>, created 2026-11-11
43. <https://assets.ing.com/asset/a75ae6d1-76cc-4309-9119-4c973ccdc18b/2026-07-01-Sadzobnik-poplatkov-za-transakcne-sluzby.pdf>
44. <https://www.cofidis.sk/sk/pomoc-a-podpora.html>
45. <https://www.wuestenrot.sk/dokumenty>, <https://www.wuestenrot.sk/vystrazne-sms>
46. <https://www.pss.sk/files/052022/obchodne-podmienky-sluzbu-moja-pss_5_2022.pdf>
47. <https://www.pss.sk/wp-content/uploads/VPSS_FO_1_2023_FINAL.pdf>
48. <https://nbs.sk/_img/documents/_legislativa/_vestnik/roz_14_2021.pdf>, consolidated text of 2021, part on statements
49. <https://www.eximbanka.sk/>
50. <https://www.pokladnica.sk/sk/sluzby/vseobecne-podmienky>
51. <https://www.cdcp.sk/>
52. <https://www.banqup.com/>
53. <https://payout.one/en/faq/>
