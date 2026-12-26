# Czech banks without a known format

Every institution of the ČNB list (version 256, valid from 2026-12-01 [1]) that has no document of its own, then banks outside the list and
banks that ended. Version 257, valid from 2027-01-04, adds and removes no bank: 6600 Banking Circle gets the BIC `BCIRCZ22XXX` and joins the
payment system CERTIS [1]. Checked 2026-12-26. None of the formats here has a sample, so none is supported.

With a document: [0100](cz-kb.md), [0300](cz-csob.md), [0600](cz-moneta.md), [0800](cz-ceskasporitelna.md), [2010](cz-fio.md),
[2060](cz-citfin.md), [2250](cz-creditas.md), [2700](cz-unicredit.md), [3030](cz-airbank.md), [5500](cz-raiffeisenbank.md),
[6210](cz-mbank.md), [8620](cz-comgate.md), and the ended [6100](cz-equabank.md).

## The bank sends a mail, nobody shows its text

| Code | Bank                                   | What is known                                                                                                                                     | Source |
| ---- | -------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| 0710 | Česká národní banka                    | "e-mailová pravidla pro transakce": all or chosen transactions with the balance after them, not encrypted; statements as sealed PDF             | [2][45] |
| 2070 | TRINITY BANK                           | original banking: an e-mail that an order was entered, chosen for each payment. TRINITY Banking, rolled out since 2026: card authorisations by app or e-mail, a failed one always; no notice of a credit in either manual | [3] |
| 2200 | Peněžní dům                            | the director named notices about movements by SMS or e-mail in an old interview; the price list from 2025-06-01 has only the SMS. A meeting on 2026-12-15 was to vote on its dissolution, the result was not found | [4][46] |
| 2600 | Citibank Europe                        | statements by e-mail in password-protected files; no movement notice found                                                                        | [5]    |
| 5800 | J&T BANKA                              | ePortal: balance at an interval, movement above an amount at once; up to three e-mail addresses each; the manual is from 2017                     | [6]    |
| 6000 | PPF banka                              | informational e-mail free; balance, booked transactions, today's transactions **not booked yet**, card used or refused, each set separately. Not every detail is in the mail | [7][47] |
| 6300 | BNP Paribas                            | the group's Connexis Cash mails payment status updates "on your outgoing and incoming flows"; a group page, the Czech site only links Connexis    | [22]   |
| 7950 | Raiffeisen stavební spořitelna         | yearly statement by e-mail in a password-protected file                                                                                           | [8]    |
| 7960 | ČSOB Stavební spořitelna               | statements by e-mail after consent                                                                                                                | [9]    |
| 8030 | Volksbank Raiffeisenbank Nordoberpfalz | statement in internet banking or by e-mail, monthly. Movements and balance only by SMS                                                            | [23]   |
| 8060 | Stavební spořitelna České spořitelny   | yearly statement by e-mail                                                                                                                        | [10]   |
| 8090 | Česká exportní banka                   | electronic statement, free; the channel is not named                                                                                              | [11]   |
| 8150 | HSBC Continental Europe                | HSBCnet alerts on balance and transactions by e-mail or SMS, by a page of the British HSBC Innovation Banking; not confirmed for the Czech branch | [24]   |

## No e-mail notice found

The bank keeps accounts for people or companies. The source names the site, manual, terms or price list that was opened.

| Code | Bank                                    | What the source says                                                                                                                | Source |
| ---- | --------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------- | ------ |
| 2220 | Artesa                                  | manual: the settings hold only formats and password; the price list has a message "on request" by SMS or e-mail, not explained      | [25]   |
| 3060 | PKO BP, Czech Branch                    | iPKO biznes mails a confirmation of an outgoing transfer; the administrator's guide names no notice of a credit                     | [26]   |
| 3500 | ING Bank                                | companies only since the retail exit in 2021; the InsideBusiness guide has notifications in the application, about payments to sign | [27]   |
| 4300 | Národní rozvojová banka                 | statements go to the client's data box, no notice found                                                                             | [12]   |
| 6200 | COMMERZBANK                             | the page of its corporate portal names no movement notice; the Czech price list and terms did not load                              | [28]   |
| 6363 | Partners Banka                          | notices only in the app, the bank says they cannot be sent by e-mail                                                                | [13]   |
| 6700 | VÚB, branch Praha                       | the InBiz overview and terms and the price list name none; statements PDF and MT940                                                 | [29]   |
| 7101 | Penta Bank, Czech branch                | push and SMS only, by the account pages and price lists; in the list since version 256                                              | [30]   |
| 7910 | Deutsche Bank                           | the Czech site and the Autobahn guides name none                                                                                    | [31]   |
| 8040 | Oberbank                                | push notices in the app, no e-mail notice found                                                                                     | [14]   |
| 8198 | FAS finance company                     | euro payment accounts for people and companies; the terms give the statement in internet banking and name no notice                 | [32]   |
| 8220 | Payment execution                       | open: its site is an empty page and no other source describes its accounts                                                          | [43]   |
| 8250 | Bank of China                           | the pages on corporate online banking name none; no manual is public                                                                | [33]   |
| 8255 | Bank of Communications                  | the site offers companies "Accounts and Settlement" and describes no electronic banking                                             | [34]   |
| 8265 | Industrial and Commercial Bank of China | current accounts for companies in CZK, EUR, USD and CNY; the site describes no notice                                               | [35]   |
| 8660 | PAYMONT                                 | the manual of the internet banking: a confirmation by e-mail when the client enters a payment, nothing on credits                   | [36]   |

A portal can offer more than its public documents say, so this is "not documented", not "does not exist". Only Partners Banka denies it.

## No current accounts

| Code | Institution                | What it does                                                                                      | Source |
| ---- | -------------------------- | ------------------------------------------------------------------------------------------------- | ------ |
| 2100 | ČSOB Hypoteční banka       | mortgages                                                                                         | [37]   |
| 6600 | Banking Circle             | accounts for banks and payment companies; in CERTIS from 2027-01-04 [1]                           | [38]   |
| 7970 | MONETA Stavební Spořitelna | building savings and loans; the bank's own page refused the request, taken from a comparison site | [39]   |
| 7990 | Modrá pyramida             | building savings and loans                                                                        | [40]   |
| 8500 | Multitude Bank             | savings for people; payment accounts only for regulated institutions                              | [41]   |
| 8610 | Devizová burza             | currency exchange and payments; a deal is confirmed by e-mail                                     | [42]   |

## Outside the list

| Service | What is known                                                                                            | Source |
| ------- | -------------------------------------------------------------------------------------------------------- | ------ |
| Revolut | the help describes notices in the app; no page confirms an e-mail about an incoming transfer             | [15]   |
| Wise    | e-mail notices "transfers and balances" can be turned on; the text was not found                         | [16]   |

## Ended banks

| Code | Bank                          | End                                                                          | Mail                                                   | Source |
| ---- | ----------------------------- | ---------------------------------------------------------------------------- | ------------------------------------------------------ | ------ |
| 6800 | Sberbank CZ, before that Volksbank CZ | in liquidation, still in the list                                    | iDoklad paired its credits from "Nový notifikační e-mail"; the text is not shown | [1][17] |
| 3050 | Hello bank (BNP Paribas Personal Finance) | code cancelled                                                   | formatted e-mail about transfers, not about card payments; the text is not shown | [1][18] |
| 2310 | ZUNO                          | part of the business transferred, code ran to 2017-11-30                      | the help lists only SMS notices                        | [1][19] |
| 4000 | LBBW Bank CZ, then Expobank CZ, then Max banka | merged into Banka CREDITAS, code ran to 2025-04-08          | a parser of Expobank's mail has its labels, no text    | [1][44] |
| 0600 | GE Money Bank                 | renamed to [MONETA](cz-moneta.md), same code                                 | Info Servis existed under the old name; the text is not shown | [1][20] |
| 6100 | Equa bank                     | merged into Raiffeisenbank                                                   | see [cz-equabank.md](cz-equabank.md)                   | [1]    |
| 2030 | AKCENTA, later Československé úvěrní družstvo | in liquidation, code cancelled 2021-06-01                    | not found                                              | [1][48] |
| 2240 | Poštová banka, Czech branch   | code cancelled 2021-07-01                                                    | not found                                              | [1]    |
| 2260 | NEY spořitelní družstvo       | in liquidation since 2026-07-01, code cancelled the same day                 | not found; the terms name only the statement by e-mail | [1][49] |
| 7980 | Wüstenrot hypoteční banka     | merged into MONETA, code cancelled 2021-07-01                                | not found                                              | [1]    |

## Limits of this survey

- The Internet Archive answered only part of the time on 2026-12-26. Its index was searched for the ended banks by words such as "notifik"
  and "oznamen" in the address; for Sberbank, LBBW, Expobank and Max banka no help page on notices came up.
- For Poštová banka and Wüstenrot the archive's index has no address about notices of movements; for AKCENTA and NEY it was offline. Also
  searched: the live web, the site of NEY, and the bank lists of iDoklad and FAPI, which name none of the four. The Czech sites of Poštová
  banka and Wüstenrot are gone.
- The site of J&T BANKA showed only a notice of an outage, its ePortal manual still opened.
- DKIM keys can be found only by guessing the selector. Tried: `mta dkim default selector1 selector2 s1 s2 mail k1 google key1 2024 2025
  2026 smtp email dkim1 dkim2 sel1 bank info csob kb fio rb mbank`. "No key" in the documents means none of these. A selector
  can look like anything: `ab` of Air Bank, `20160512` of Fio and `scph0521` of KB+ are known only from real mails.
- Shoptet pairs through its own bank connection or an uploaded ABO file, and Money S3 imports files, so neither shows a mail [21].

## Sources

Read 2026-12-26.

1. <https://www.cnb.cz/cs/platebni-styk/ucty-kody-bank/>, `kody_bank_CR.csv`, the next version `kody_bank_CR_257.csv` and the history `kody_bank_CR_zmeny.pdf`
2. <https://www.cnb.cz/export/sites/cnb/cs/platebni-styk/.galleries/sluzby_pro_klienty/download/Zadost_o_zruseni_vysvetlivky.pdf>
3. <https://www.trinitybank.cz/ke-stazeni/>: manual of TRINITY Banking 1.2 from 2026-11-20 (`/download/3344`, page 51), manual of the original banking from 2025-09-12 (`/download/2637`), price list from 2026-10-05 (`/download/3185`)
4. <https://www.finance.cz/clanky/240014-riedlova-ziskani-vlastniho-bankovniho-kodu-bylo-nejvyznamnejsim-krokem>
5. <https://www.citibank.com/icg/sa/emea/czech/assets/docs/Czech_Republic_Cash_Management_User_Guide_Dual_language_MAST_2.0_05_2022.pdf>
6. <https://e-portal.jtbank.cz/client/data/Dokumentace_ePortal_cs.pdf>, version 3.1, file of 2017-12-18, page 33
7. <https://www.ppfbanka.cz/cs/document/download/8473>, <https://www.ppfbanka.cz/cs/document/download/7623>
8. <https://www.rsts.cz/aktuality/vypisy-z-uctu-a-potvrzeni-o-urocich-za-rok-2025-357>
9. <https://www.csobstavebni.cz/faq>, seen only as a search result
10. <https://cdn0.erstegroup.com/content/dam/cz/csas/burinka_csas_cz/dokumenty/navody/caste_dotazy_k_vypisum.pdf>
11. <https://www.ceb.cz/storage/Product_DocumentTranslation/1-2000/4c1392ef-b7a1-460e-8114-611a04a28cfe_file_261102-ceb-sazebnik-cen-v1-0.pdf>, seen only as a search result
12. <https://www.nrb.cz/vypisy-z-uctu-nove-posilame-klientum-do-datove-schranky/>, seen only as a search result
13. <https://www.partnersbanka.cz/caste-dotazy/obecne>
14. <https://www.oberbank.cz/oberbank-app>
15. <https://help.revolut.com/help/profile-and-plan/profile-plan/notifications/how-do-i-manage-my-notifications/>, seen only as a search result
16. <https://wise.com/help/articles/2952327/how-do-i-manage-my-notifications>
17. <https://www.idoklad.cz/blog/navod-jak-mobilni-aplikaci-idoklad-propojite-s-bankovnim-uctem>
18. <https://web.archive.org/web/20210119051634/https://spolu.hellobank.cz/t/notifikace-o-pohybech-na-uctu/11762>, <https://web.archive.org/web/20210119042643/https://spolu.hellobank.cz/t/e-mailove-notifikace/14112>
19. <https://web.archive.org/web/20120331034742/http://www.zuno.cz:80/ucty/sms-notifikace/>
20. <https://napoveda.fapi.cz/>, a picture of the GE Money settings in the MONETA article
21. <https://podpora.shoptet.cz/parovani-plateb/>
22. <https://cashmanagement.bnpparibas.com/fr/node/68>, <https://www.bnpparibas.cz/en/>
23. <https://atruvia.scene7.com/is/content/atruvia/Produktove_podminky_k_platebnim_uctum_ID_351321>, article 6; <https://atruvia.scene7.com/is/content/atruvia/Produktove_podminky_k_IB_ID_354701>, article 2.8; both linked from <https://www.vr-nopf.cz/agb.html>
24. <https://www.hsbcinnovationbanking.com/gb/en/products/hsbcnet>
25. <https://www.artesa.cz/wp-content/uploads/dokumenty/manual-internetoveho-bankovnictvi-artesa-ideal.pdf>, chapter 7; <https://www.artesa.cz/wp-content/uploads/dokumenty/sazebniky-poplatku-260501.pdf>
26. <https://www.pkobp.pl/aktualnosci/bankowosc-elektroniczna/ipko-biznes-nowosc-automatyczne-potwierdzenie-przelewu-log>, <https://www.pkobp.pl/media_files/d706724f-634d-4c0a-9a05-5b3d3b4047ca.pdf>
27. <https://assets.ing.com/m/595a6fb65038528b/original/IBP-CEE-Reference-guide.pdf>, <https://assets.ing.com/m/3a4b59f1f143cde9/original/InsideBusiness-Payments-User-manual-CZ.pdf>; retail exit <https://www.banky.cz/clanky/ing-bank-konci-klienti-mohou-prejit-k-raiffeisenbank/>, seen only as a search result
28. <https://www.commerzbank.com/account-cashmanagement/products/international-corporate-portal/>
29. <https://www.vub.cz/files/elektronicke-bankovnictvi/inbiz/inbiz4vub_cz.pdf>, <https://www.vub.cz/files/elektronicke-bankovnictvi/inbiz/inbiz4prg_obchodni-podminky_cze_e-sign.pdf>, <https://www.vub.cz/files/informacni-servis/sazebnik-vop/sazebnik-02-06-2025-cz.pdf>
30. <https://www.pentabank.cz/firmy-a-podnikatele/bezny-ucet-pro-firmy-a-instituce>, <https://www.pentabank.cz/individualni-klienti/bezny-ucet>, <https://www.pentabank.cz/dokumenty/cenik-produktu-a-sluzeb>
31. <https://country.db.com/czech-republic/>, <https://corporates.db.com/files/documents/dbwelcome/P25DLS7053-AutoBahn-Guide.pdf>, <https://static.autobahn.db.com/microSite/html/cash-inquiry.html>
32. <https://www.fasfinance.com/wp-content/uploads/2023/08/terms-payment-account-from-01072021.pdf>, article 4.5
33. <https://www.boc.cn/cz/en/custserv/cs2/201801/t20180118_11195810.html>, <https://www.boc.cn/cz/en/cbservice/cbo/201801/t20180118_11196221.html>
34. <https://www.bankcomm.com/BankCommSite/shtml/Prague/en/2601129/list.shtml?channelId=2601129>
35. <https://cz.icbc.com.cn/en/column/1438058791160922274.html>
36. <https://www.paymont.eu/wp-content/uploads/2023/05/Uzivatelska_prirucka_IB_Paymont_04-05-2023.pdf>
37. <https://www.csobhypotecni.cz/>
38. <https://www.bankingcircle.com/accounts/>
39. <https://www.banky.cz/banky/moneta-stavebni-sporitelna/>, seen only as a search result
40. <https://www.kb.cz/cs/modra-pyramida/produkty>
41. <https://www.multitudebank.com/payments>, <https://www.multitudebank.com/>
42. <https://devizovaburza.cz/>
43. <https://www.paymentexecution.cz/>
44. <https://github.com/Filvanecek/bankparserimap/blob/6e66ebb62a48513a18d171eeb93f4f1f2ede126f/src/Banks/Expobank.php#L19-L54>
45. <https://www.cnb.cz/export/sites/cnb/cs/platebni-styk/.galleries/sluzby_pro_klienty/download/podminky_vedeni_uctu_prav_osoby.pdf>, valid from 2026-10-01, page 15
46. <https://peneznidum.cz/informace/sazebnik-a-stanovy/>, <https://peneznidum.cz/2026/11/27/pozvanka-na-mimoradnou-clenskou-schuzi-4/>
47. <https://www.ppfbanka.cz/cs/document/download/6341>, part III of the manual, version of 2016-02-29, chapter 3; <https://www.ppfbanka.cz/cs/document/download/8291>, security rules from 2025-11-10, still name the notices
48. <https://www.banky.cz/druzstevni-zalozny/akcenta/akcenta-konto/>
49. <https://finex.cz/banka/ney-sporitelni-druzstvo/>, terms from 2023-04-01 at <https://ney.cz/dokumenty-ke-stazeni>
