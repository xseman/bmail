# ČSOB (cz-csob)

| Fact           | Value                                                                                                            |
| -------------- | ---------------------------------------------------------------------------------------------------------------- |
| Country, codes | CZ, bank code 0300, BIC CEKOCZPP [1]. Poštovní spořitelna has no code of its own in the list                      |
| Service        | "Moje info" in internet banking [2]; "CEB Info" in ČSOB CEB for companies [3]                                     |
| State          | active                                                                                                           |
| Senders        | `noreply@csob.cz` for Moje info [5][12], `notification@csob.cz` for CEB [11][13][14]; SPF `-all`, DMARC `p=reject`, DKIM selectors `s1`, `s2`; the selector `alpha` of a mail from 2020 [11] is gone. `postovnisporitelna.cz` uses the same mail servers and keys [9] |
| Languages      | the user picks the language with the contact [2][3]; Czech was found, English only from CEB [14]                                    |
| Checked        | 2026-12-26                                                                                                       |

## Switching it on

| Banking          | Path                                                                                             |
| ---------------- | ------------------------------------------------------------------------------------------------ |
| Internet banking | Nastavení → Moje info → Účty a platby → contact e-mail and language, then Platby → Zaúčtovaná platba → E-mail [2][4] |
| CEB              | Nastavení → CEB Info → Nová notifikace → Zaúčtování platby [3][4]                                |

Filters: domestic, foreign and SEPA, card; credited or debited; amount above, below, between or equal; account; VS, SS, KS [2]. CEB has an
amount range, transaction groups and Debet/Kredit [4]. The bank's app cannot set e-mail notices [4].

Not a booked credit, although the mail looks alike: "Podaná platba" (order accepted), "Neprovedená platba" and "Vyřazená platba ze
zpracování" (failed) [2]. A CEB user can also have a confirmation of one order sent to anyone: booked, or could not be booked [3].

CEB Info also reports balances, statements, payments to sign, card authorisations and card limits [3]. The manual shows the settings, not
the mails. Its edition of April 2023 is still the one that the bank links [17]; both sets of terms name the services: CEB from 2026-07-01,
internet banking from 2026-11-01 [18].

## Formats

| Format id         | Sent when                          | Body    | Attachments | In use      | Evidence | Sample |
| ----------------- | ---------------------------------- | ------- | ----------- | ----------- | -------- | ------ |
| `notice`          | Zaúčtovaná platba in Moje info     | HTML table; some sources show its text | none seen | seen 2024, 2026 | `real` | [`testdata/cz-csob/notice`](../../testdata/cz-csob/notice) |
| `notice` with a balance | Moje info, balance; no movement | HTML table | none seen | fixture of 2026 | `inferred` [15] | `balance` in the same directory |
| `ceb-info`        | Zaúčtování platby in CEB Info      | text, one or more movements | none seen | seen 2018 to 2024 | `real` | [`testdata/cz-csob/ceb-info`](../../testdata/cz-csob/ceb-info) |
| `order`           | the bank accepted an order, **nothing is booked** | HTML table, shown as text of a forwarded mail | none seen | fixture of 2026 | `inferred` [16] | [`testdata/cz-csob/order`](../../testdata/cz-csob/order) |
| failed payment, foreign advice, card authorisation | set separately [2][3] | unknown | unknown | offered 2026 | none | none, unsupported |
| statement         | "Zasílání výpisů" [2][3]           | unknown | PDF or TXT from CEB [3] | offered 2026 | none for the mail | none, unsupported |

The statement files are documented: TXT [6], MT940 in windows-1250 with the extension `.STA` [7]. Internet banking makes PDF, TXT, SEPA XML
and GPC [8]. The CEB manual names e-mail delivery only for PDF and TXT [3].

### notice

```
dne 10.1.2024 byla na účtu 1000000005 zaúčtována transakce typu: Příchozí úhrada.
Parametry platby
Účet
1000000005/0300
Účet protistrany
2200000004/0800
Název protistrany
Testovací firma s.r.
Datum účtování
10.1.2024
Částka
+1 771,20 CZK
Variabilní symbol
0020240101
Konstantní symbol
1178
Specifický symbol
0020240102
Zpráva pro příjemce
Testovaci zprava
Zůstatek na účtu po zaúčtování transakce: +100 000,00 CZK.
```

A label and its value are on separate lines; a missing value has no label.

| Label                                      | Field                          |
| ------------------------------------------ | ------------------------------ |
| `transakce typu:`                          | `description`                  |
| `Účet`                                     | `account`                      |
| `Účet protistrany`, `Název protistrany`    | `counterpartyAccount`, `counterpartyName` |
| `Datum účtování`                           | `date`, no time                |
| `Částka`                                   | `amount`, `currency`; printed with a sign |
| `Variabilní symbol`, `Konstantní symbol`, `Specifický symbol` | `vs`, `ks`, `ss` |
| `Zpráva pro příjemce`                      | `message`                      |
| `Zůstatek na účtu po zaúčtování transakce` | `balance`, printed with a sign |

Subject: `Moje info - Avízo` [5][12]. The balance has the subject `Moje info - Zůstatek na účtu` and can cover several accounts [15].

The bank leaves the rows it does not use inside HTML comments, among them `Specifický symbol` with 0, so comments go before the text is read.

### ceb-info

```
Dne 5.12.2023 byla na účtu 1000000005 zaúčtována zahraniční transakce.

Název smlouvy: Vzor International a.s.
Číslo smlouvy: 40000001
Majitel smlouvy: Vzor a.s.
Účet: 1000000005, CZK, VZOR INTERNATION
BIC: CEKOCZPP
Částka: +3 300,00 CZK
Účet protistrany/IBAN: SK24 1100 0000 0027 0000 0019
BIC/SWIFT: TATRSKBX
Název protistrany: VZOR PETER
Adresa protistrany: Vzorova 1
123 45  BRATISLAVA
SLOVENSKO
Kód poplatku: SHA
Číslo transakce ČSOB: 4012345678
Reference plátce: VI98765432100
Účel platby: VZOR PETER BRATISLAVA SLOVENSKO 6860000001

Zůstatek na účtu po zaúčtování transakce: +12 345 678,90 CZK.
```

| Czech                                      | English                        | Field                              |
| ------------------------------------------ | ------------------------------ | ---------------------------------- |
| `Dne … byla na účtu … zaúčtována`          | `On …, … was posted on account …` | `date`, no time, day first in both; `account` |
| `transakce typu: …`, `SEPA převod`, `zahraniční transakce`, `hotovostní transakce`, `transakce platební kartou` | `Incoming payment` | `description` |
| `Částka`                                   | `Amount`                       | `amount`, `currency`; printed with a sign |
| `Zaslaná částka platby`                    | not seen                       | `originalAmount`, `originalCurrency`; `Kurz` is not in the model |
| `Účet protistrany`, `Účet protistrany/IBAN` | `From account`                | `counterpartyAccount`              |
| `BIC/SWIFT`                                | not seen                       | `counterpartyBank`; the line `BIC` is ČSOB itself |
| `Název protistrany`                        | `Counterparty name`            | `counterpartyName`                 |
| `Variabilní symbol`, `Konstantní symbol`, `Specifický symbol` | `Variable code`, `Constant code`, `Specific code` | `vs`, `ks`, `ss`; can be printed as zeros |
| `Reference plátce`                         | not seen                       | `reference`                        |
| `Číslo transakce ČSOB`                     | not seen                       | `bankReference`                    |
| `Zpráva příjemci`, `Účel platby`           | `Message to beneficiary`       | `message`, can have several lines  |
| `Zůstatek na účtu po zaúčtování transakce` | `Account balance after the transaction has been posted` | `balance` |

Subjects: `CEB Info: Zaúčtování platby` [11][13], `CEB Info: Payment posted` [14].

- The payer's text ends only at the balance line. A payer can write a whole second movement into it, so one balance line means one movement.
- The English mail has a comma in thousands and a decimal dot. Its five balances do not follow each other in the printed order [14].

### order

```
dne 16.11.2026 jsme přijali následující příkaz.

*Parametry příkazu*
Typ příkazu Okamžitý příkaz k úhradě
Účet 000000-1000000005/0300
Účet protistrany 000000-2200000004/0800
Částka -250,00 CZK
Datum splatnosti 16.11.2026
Variabilní symbol 4321
```

| Text                               | Field                                                |
| ---------------------------------- | ---------------------------------------------------- |
| `jsme přijali následující příkaz`  | status **`pending`**: accepted, a second mail reports the movement |
| `Typ příkazu`                      | `description`                                        |
| `Účet`, `Účet protistrany`         | `account`, `counterpartyAccount`, padded with zeros  |
| `Částka`                           | `amount`, `currency`; printed with a sign            |
| `Datum splatnosti`                 | `date`                                               |
| `Variabilní symbol`                | `vs`                                                 |

Subject: `Moje info - Potvrzení přijetí platebního příkazu`. The asterisks come from Gmail, which forwarded the mail [16].

## Gaps

- Foreign and card variants of `notice`, an English mail from Moje info, a whole mail of `order` and of the balance.
- Text of a failed payment ("Neprovedená platba", "Vyřazená platba ze zpracování").
- Mail text of the ČSOB payment gateway. Dativery sold a connector that reads payments from that mail, without a sample; its page now leads
  to the list of all connectors [10].
- Searched: bank help and manuals, Fakturoid, iDoklad, FAPI, Redbit, SuperFaktura, Webtrh, GitHub parsers.

## Sources

Read 2026-12-26.

1. <https://www.cnb.cz/cs/platebni-styk/ucty-kody-bank/>
2. <https://online.csob.cz/web/csob-napoveda/nastaveni/moje-info/ucty-a-platby>
3. <https://www.csob.cz/documents/10710/36574/ceb-uzivatelska-prirucka-cz.pdf>, edition of 2023-04-25, opens only in a browser; chapter 13.6 and the parts on statements and payment confirmation
4. <https://www.fakturoid.cz/podpora/parovani/csob>, <https://podpora.redbit.cz/navod/parovani-plateb-csob/>
5. <https://github.com/radekhulan/myinvoice/blob/7f21325a606f70a224884589092cd10e50781c5d/api/tests/Unit/Bank/CsobBankEmailNoticeParserTest.php#L18-L158>
6. <https://www.csob.cz/documents/10710/1927786/ceb-vypisy-format-txt.pdf>
7. <https://www.csob.cz/documents/10710/1927786/ceb-vypisy-ve-formatu-mt940-cz.pdf>
8. <https://online.csob.cz/web/csob-napoveda/prehledy/vypisy/elektronicke-vypisy>
9. DNS answers for `csob.cz` and `postovnisporitelna.cz`
10. `https://www.dativery.com/en/s/payments-from-csob-platebni-brana-to-flexibee-by-email/`, now <https://www.dativery.com/cs/s/>
11. <https://github.com/remp2020/crm-payments-module/blob/2a22d7ac313be95db44636a9f8a8cc3bf99a2fdb/docs/csob.eml>, sender in <https://github.com/remp2020/crm-payments-module/blob/2a22d7ac313be95db44636a9f8a8cc3bf99a2fdb/src/Commands/CsobMailConfirmationCommand.php#L50>
12. <https://github.com/karelbartunek/bank-email-aviso/blob/8e12cfc2b02612612807ac8415730934db8d7333/tests/resources/CZ/csob_html_0.txt>, <https://github.com/karelbartunek/bank-email-aviso/blob/8e12cfc2b02612612807ac8415730934db8d7333/tests/resources/CZ/csob_html_1.txt>
13. <https://github.com/karelbartunek/bank-email-aviso/blob/8e12cfc2b02612612807ac8415730934db8d7333/tests/resources/CZ/csob_2.txt>, <https://github.com/karelbartunek/bank-email-aviso/blob/8e12cfc2b02612612807ac8415730934db8d7333/tests/resources/CZ/csob_multi_0.txt>; more CEB texts without headers in <https://github.com/tomaj/bank-mails-parser/tree/cc9a6ca87e88bb3eaf2beea2c809c99501dd491f/tests/fixtures/csob-cz>
14. <https://registry.npmjs.org/csob-email-parser/-/csob-email-parser-1.0.0.tgz>, `fixtures/constants.ts`
15. <https://github.com/hearthlog/hearthlog-module-finance/blob/6da3b49bfe99a38c584a71c0d7f4ae197f538122/test-fixtures/csob-balance.eml>
16. <https://github.com/vichpetr/rodinne-finance/blob/1f12d7530ba887a1588698bf6bd369a9f3979a08/apps/web/test/statements/fixtures.ts#L1157-L1174>
17. <https://www.csob.cz/firmy/prehled-on-line-kanalu-a-aplikaci/csob-ceb>, needs JavaScript
18. <https://www.csob.cz/csob/obchodni-podminky>, needs JavaScript
