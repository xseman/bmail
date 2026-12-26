# Japan Post Bank, ゆうちょ銀行 (jp-yucho)

| Fact      | Value                                                                                                                    |
| --------- | ------------------------------------------------------------------------------------------------------------------------ |
| Country   | JP, bank code 9900 [1]                                                                                                   |
| Service   | usage notices of the debit card ゆうちょデビット [2]; notices of ゆうちょダイレクト for the account [4]                  |
| State     | active                                                                                                                   |
| Senders   | `yuchodebit@jp-bank.japanpost.jp` for the debit card, `information@jp-bank.japanpost.jp` for ゆうちょダイレクト [3]; no DMARC record on the domain [6] |
| Languages | Japanese                                                                                                                 |
| Checked   | 2026-12-26                                                                                                               |

The bank publishes the addresses it writes from [3]. Its credit cards have senders at `jp-bank-card.jp` [3].

## Switching it on

Debit card: the terms say that the bank sends a mail for every use, to the address from ゆうちょデビット会員WEB, or to the one from the
application [2]. The client changes the notices in 会員WEB [1].

Account: ゆうちょダイレクト keeps up to four addresses, and each has its own choice of notices. The kinds are ワンタイムパスワード,
取扱確認 (result of an order), 入金お知らせ (money came in) and news [4].

## Formats

| Format id | Sent when                                    | Body                | Attachments | In use       | Evidence   | Sample |
| --------- | -------------------------------------------- | ------------------- | ----------- | ------------ | ---------- | ------ |
| `debit`   | the bank accepted a payment by debit card    | text, `ISO-2022-JP` | none seen   | seen 2026-08 | `real` [5] | [`testdata/jp-yucho/debit`](../../testdata/jp-yucho/debit) |
| final sum of a debit payment | it differs from the first one [2][5] | unknown  | unknown     | offered 2026 | none       | none, unsupported |
| 入金お知らせ | a transfer or a payment slip came in, at once [4] | unknown     | unknown     | offered 2026 | none       | none, unsupported |
| 取扱確認  | result of an order in ゆうちょダイレクト [4] | unknown             | unknown     | offered 2026 | none       | none, unsupported |
| ご利用通知 of a credit card | from `statement-y2@pc1.jp-bank-card.jp` [3] | unknown | unknown | offered 2026 | none     | none, unsupported |

### debit

```
ゆうちょデビットのご利用を受け付けました。

利用日時  2026/08/11 10:50:56
利用店舗  RAKUTEN MOBILE USAGE F
利用金額  3,171円
利用通貨  JPY
承認番号  123456
```

| Japanese     | English          | Field                                          |
| ------------ | ---------------- | ---------------------------------------------- |
| `利用日時`   | date and time    | `date`, Japan time                             |
| `利用店舗`   | shop             | `counterpartyName`, can differ from the real name |
| `利用金額`   | sum              | `amount`                                       |
| `利用通貨`   | currency         | `currency`                                     |
| `承認番号`   | approval number  | not read                                       |

The payment is `pending`: the mail calls the sum provisional (暫定金額). A second mail comes only when the final sum differs [2][5], so a
missing second mail does not mean that the payment was not charged. Subject: `【ゆうちょデビット】ご利用のお知らせ` [5].

## Gaps

- A payment in another currency: how the sum and `利用通貨` look is not known, so a mail with another currency than JPY is refused.
- Text of the second mail and of the notices of the account. Searched the bank's pages and GitHub, see
  [implementations](../research/implementations-world.md).

## Sources

Read 2026-12-26.

1. <https://www.jp-bank.japanpost.jp/kojin/cashless/yuchodebit/kj_cl_yd_index.html>
2. Terms of the debit card, article 18, in force from 2022-11-28: <https://www.jp-bank.japanpost.jp/kitei/pdf/debit.pdf>
3. <https://www.jp-bank.japanpost.jp/crime/security/crm_sc_maillist.html>
4. <https://www.jp-bank.japanpost.jp/direct/pc/service/dr_pc_sv_index.html>
5. <https://github.com/kevinher7/mail-bean/blob/19f36606bd55c629e366b90c479d8f729773c38c/tests/fixtures/yucho-debit-01.eml>
6. DNS answers for `jp-bank.japanpost.jp`
