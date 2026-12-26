# SMBC, Sumitomo Mitsui Banking Corporation (jp-smbc)

| Fact      | Value                                                                                                                       |
| --------- | --------------------------------------------------------------------------------------------------------------------------- |
| Country   | JP                                                                                                                          |
| Service   | 電子メール配信サービス (e-mail delivery service), free [1]                                                                  |
| State     | active                                                                                                                      |
| Senders   | `SMBC_kakunin@dn.smbc.co.jp` for the service and `SMBC_service@dn.smbc.co.jp` for accepted orders by the bank's list [2]; the second one in real mails about withdrawals [8][9]; SPF `~all`, DMARC `p=reject` [10] |
| Languages | Japanese                                                                                                                    |
| Checked   | 2026-12-26                                                                                                                  |

Notices of cards come from the card company and have their own page, [jp-smbccard](jp-smbccard.md).

## Switching it on

SMBCダイレクト → メールアドレス登録・変更. Clients who registered an address since 2019-10-21 have it on. Two more addresses can get the
withdrawals from a chosen sum (出金みまもりメールアドレス) [1].

| Option                       | Effect                                                                  |
| ---------------------------- | ----------------------------------------------------------------------- |
| details (明細) shown or not  | without them the notice of a transfer has no sum and no payer [4]       |
| account number shown or not  | without it the line `入金口座` or `出金口座` is missing [3]             |

The bank does not report every movement: no transfers from abroad on the way in [13], no Pay-easy, web transfer service and some direct
debits on the way out [1].

## Formats

| Format id | Sent when                                         | Body      | Attachments | In use                | Evidence                        | Sample |
| --------- | ------------------------------------------------- | --------- | ----------- | --------------------- | ------------------------------- | ------ |
| `account` | transfer in, cash by card, direct debit           | text      | `smime.p7s` by the bank [7] | seen 2026 | `published` [3][6], `real` [8][9] | [`testdata/jp-smbc/account`](../../testdata/jp-smbc/account) |
| transfer in without details | the client hid the details [4]  | text      | the same    | offered 2026          | `published` [4]                 | none, unsupported: no sum |
| 口座引き落としの事前お知らせ | a direct debit the day before [5] | text   | the same    | offered 2026          | `published` [5]                 | none, unsupported: nothing moved yet |
| 口座引き落とし未済のお知らせ | a direct debit failed [5]         | text   | the same    | offered 2026          | `published` [5]                 | none, unsupported: nothing moved |
| 取引受付完了のお知らせ | an order was accepted [11]              | text      | the same    | offered 2026          | `published` [11]                | none, unsupported: no sum |
| Web21 @Mail | credit, withdrawal, low balance of a company [12] | unknown   | the same    | offered 2026          | `published`, a picture          | none, unsupported |

### account

```
三井住友銀行より、以下の振込入金についてお知らせします。

入金口座　：　テスト支店　普通　口座番号0000001
入金日　　：　2026年11月12日
金額　　　：　123,456円
内容　　　：　振込　カ）ミツイスミトモギンコウ
（2026年11月12日10時05分現在（配信番号：0000001－0001））
```

```
三井住友銀行より、口座引落しについてお知らせします。

出金日　：　2026年01月06日
出金額　：　1,000円
内容　　：　PAYPAY
```

| Japanese                                 | English                          | Field                                                     |
| ---------------------------------------- | -------------------------------- | --------------------------------------------------------- |
| `以下の振込入金について`                 | about the transfer received      | `booked` credit                                           |
| `キャッシュカードでの出金`, `口座引落し` | cash card withdrawal, direct debit | `booked` debit                                          |
| `入金口座`, `出金口座`                   | account of the credit, debit     | `account`, the number behind `口座番号`; can be missing   |
| `入金日`, `出金日`                       | day of the credit, debit         | `date`, a day without a time                              |
| `金額`, `出金額`                         | sum                              | `amount`, JPY                                             |
| `内容`                                   | content                          | `description`; behind `振込` stands `counterpartyName`    |

Subjects: `【三井住友銀行】振込入金のお知らせ`, `【三井住友銀行】口座出金通知のお知らせ` in the examples of the bank [3][6],
`【三井住友銀行】口座出金のお知らせ` in real mails [8][9]. Fees and the balance are never stated.

## Gaps

- A whole mail with its signature: nobody showed one, the bank only says that all its mails are signed [7].
- Which of the two addresses sends a transfer in. The domain is the same for both.
- The line breaks of a transfer in and of a cash withdrawal: the examples of the bank are tables on a page.

## Sources

Read 2026-12-26.

1. <https://www.smbc.co.jp/kojin/mailannai/>
2. <https://qa.smbc.co.jp/faq/show/5490?site_domain=default>, version of 2026-02-09
3. <https://www.smbc.co.jp/kojin/mailannai/mailinfo/sample_1.html>
4. <https://www.smbc.co.jp/kojin/mailannai/mailinfo/sample_2.html>
5. <https://www.smbc.co.jp/kojin/mailannai/mailinfo/sample_3.html>, without the account number <https://www.smbc.co.jp/kojin/mailannai/mailinfo/sample_4.html>
6. <https://www.smbc.co.jp/kojin/mailannai/mailinfo/sample_5.html>, without the account number <https://www.smbc.co.jp/kojin/mailannai/mailinfo/sample_6.html>
7. <https://www.smbc.co.jp/security/smime/>
8. <https://github.com/hirame6548/kakeibo-agent-template/blob/fff7aff30708f18e3bb4ef3befff0fd5aca416ac/test/parsers.test.js#L103>
9. <https://github.com/RentoYabuki06/automatic-kakeibo-app/blob/c990e710ae1428f327f78e853a66781ee0162c58/gas/Code.gs#L236>
10. DNS answers for `dn.smbc.co.jp`
11. <https://www.smbc.co.jp/kojin/direct/securi/kanryomail.html>
12. <https://www.smbc.co.jp/hojin/eb/web21/atmail/mail.html>
13. <https://www.smbc.co.jp/kojin/mailannai/furikomi/>
