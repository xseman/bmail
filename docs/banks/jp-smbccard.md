# Sumitomo Mitsui Card (jp-smbccard)

| Fact      | Value                                                                                                                       |
| --------- | --------------------------------------------------------------------------------------------------------------------------- |
| Country   | JP                                                                                                                          |
| Service   | ご利用通知サービス (usage notices) by e-mail, push of two applications or LINE [1]                                          |
| State     | active                                                                                                                      |
| Senders   | `statement@vpass.ne.jp` for credit [3][4], `smbc-debit@smbc-card.com` for debit [5]; DMARC `p=reject` on both domains [6]   |
| Languages | Japanese                                                                                                                    |
| Checked   | 2026-12-26                                                                                                                  |

The card company of the SMBC group. Notices of the bank account are on the page [jp-smbc](jp-smbc.md).

## Switching it on

The settings of the service in Vpass, for each card on its own [1].

| Option                 | Effect                                                                          |
| ---------------------- | ------------------------------------------------------------------------------- |
| channel                | e-mail, push, LINE, more of them at once                                        |
| all or from a sum      | "すべて通知" or only payments from the chosen sum                               |
| ハンドルネーム         | a nickname, so that a fake mail is easier to tell                               |

Not reported: sums up to 10 yen, regular bills, petrol stations, some hotels, ETC and PiTaPa. A refused payment is reported too [1].

## Formats

| Format id | Sent when                          | Body                | Attachments | In use       | Evidence                                    | Sample |
| --------- | ---------------------------------- | ------------------- | ----------- | ------------ | ------------------------------------------- | ------ |
| `debit`   | authorisation, デビットモード      | text, `ISO-2022-JP` | none seen   | seen 2026-08 | `real` [5]                                  | [`testdata/jp-smbccard/debit`](../../testdata/jp-smbccard/debit) |
| `credit`  | authorisation of a credit card     | text                | not shown   | seen 2026    | `real` [3], `inferred` for the refund [4]   | [`testdata/jp-smbccard/credit`](../../testdata/jp-smbccard/credit) |
| ご利用明細のお知らせ | more payments in one mail, later [3] | text       | not shown   | seen 2026    | `real` [3], without the first sentence      | none, unsupported |
| changed sum of a debit payment | the exchange rate moved it [5] | unknown | unknown    | named 2026   | none                                        | none, unsupported |
| payment refused by the client's own limits | あんしん利用制限サービス, says `利用不可となりました` [7] | text | not shown | offered 2026 | `published`, seen only as a search result | none, unsupported: nothing moved |

### debit

```
お客様のカードご利用内容（デビットモード）をお知らせいたします。
◇利用日  ：2026/08/14 17:01:13
◇利用先　：SUICA GOOGLEPAY
◇利用金額：5,000円
◇承認番号：123456
```

### credit

```
お客様のカードご利用内容をお知らせいたします。

ご利用カード：Ｏｌｉｖｅ／クレジット

◇利用日：2026/01/02 12:34
◇利用先：テスト商店
◇利用取引：買物
◇利用金額：1,234円
```

| Japanese       | English             | Field                                                                              |
| -------------- | ------------------- | ---------------------------------------------------------------------------------- |
| `利用日`       | time of use         | `date`                                                                             |
| `利用先`       | place of use        | `counterpartyName`                                                                 |
| `利用取引`     | kind                | `description`, `買物` is a purchase; credit only                                   |
| `利用金額`     | sum                 | `amount`; `円` is JPY, a foreign one is `12.50USD`; a minus is a refund            |
| `承認番号`     | approval number     | not read; debit only                                                               |
| `ご利用カード` | card                | not read, it is the name of the product                                            |

Both are `pending`: the company says that a notice reports an authorisation and confirms neither the use nor the bill [1][2].
The subject of both is `ご利用のお知らせ【三井住友カード】` [3][5]. A withdrawal at an ATM abroad costs 110 yen more than `debit` states [5].

## Gaps

- A refused payment is reported too [1], and nobody showed its text. If it has the sentence and the labels of a payment, it reads as one.
- The first sentence of `ご利用明細のお知らせ`: the source starts below it.
- The example of the company prints `ご利用先店名` where the real mails have `利用先`; it is for push and LINE [2].
- The list of senders on `smbc-card.com`: the site refuses automated reading (403), the copies [1][2] do not name them.

## Sources

Read 2026-12-26.

1. <https://www.smbc-card.com/mem/service/sec/selfcontrol/usage_notice.jsp>, read as the copy <https://web.archive.org/web/20261214162159/https://www.smbc-card.com/mem/service/sec/selfcontrol/usage_notice.jsp>
2. <https://www.smbc-card.com/mem/service/sec/selfcontrol/pop/usage_notice_sample.jsp>, read as the copy <https://web.archive.org/web/20260418074529/https://www.smbc-card.com/mem/service/sec/selfcontrol/pop/usage_notice_sample.jsp>
3. <https://github.com/hirame6548/kakeibo-agent-template/blob/fff7aff30708f18e3bb4ef3befff0fd5aca416ac/test/parsers.test.js>
4. <https://github.com/RentoYabuki06/automatic-kakeibo-app/blob/c990e710ae1428f327f78e853a66781ee0162c58/gas/Code.gs#L210>
5. <https://github.com/kevinher7/mail-bean/blob/19f36606bd55c629e366b90c479d8f729773c38c/tests/fixtures/smbc-debit-01.eml>
6. DNS answers for `vpass.ne.jp` and `smbc-card.com`
7. <https://www.smbc-card.com/mem/service/sec/selfcontrol/pop/usage_limit_sample.jsp>, the page answers 403 and web.archive.org has no copy
