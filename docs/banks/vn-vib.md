# VIB, Vietnam International Bank (vn-vib)

| Fact      | Value                                                                                                              |
| --------- | ------------------------------------------------------------------------------------------------------------------ |
| Country   | VN                                                                                                                 |
| Service   | notices of card transactions by e-mail, in the application MyVIB and by SMS [2]                                    |
| State     | active, seen 2026-03 [1]                                                                                           |
| Senders   | `info@card.vib.com.vn`, name `Ngan hang Quoc Te (VIB)`, sent through Amazon SES [1]; SPF `?all`, no DMARC record of its own [5] |
| Languages | Vietnamese                                                                                                         |
| Checked   | 2026-12-26                                                                                                         |

`vib.com.vn` answers with a check of the browser and web.archive.org did not answer. What stands on the bank's pages [2] to [4] was
**seen only as a search result**.

## Switching it on

No steps found. By the search results the notices in MyVIB are free [3] and the SMS costs 9,900 VND a month for a card [4]. They do not
say how the e-mail is turned on or off.

## Formats

| Format id | Sent when                       | Body                     | Attachments | In use       | Evidence   | Sample |
| --------- | ------------------------------- | ------------------------ | ----------- | ------------ | ---------- | ------ |
| `card`    | payment with a credit card      | HTML in `multipart/mixed` | none seen  | seen 2026-03 | `real` [1] | [`testdata/vn-vib/card`](../../testdata/vn-vib/card) |
| refused payment, card bill received | offered in MyVIB [3], by e-mail not known | unknown | unknown | seen only as a search result | none | none, unsupported |
| card statement | every month [2]            | unknown                  | unknown     | seen only as a search result | none | none, unsupported |

### card

```
Thông báo giao dịch Thẻ tín dụng VIB Online Plus 2in1

Số thẻ: 5268***1234
Chủ thẻ: NGUYEN VAN AN
Giao dịch: Thanh toán dịch vụ - hàng hóa
Giá trị: 58,000 VND
Vào lúc: 08:51 03/03/2026
Tại 7ELEVEN_1062
```

| Vietnamese                       | English                         | Field                                                       |
| -------------------------------- | ------------------------------- | ----------------------------------------------------------- |
| `Thông báo giao dịch Thẻ tín dụng` | notice of a credit card transaction | `pending`                                             |
| `Số thẻ`                         | card number                     | `card`, masked as the bank prints it                        |
| `Chủ thẻ`                        | card holder                     | not read                                                    |
| `Giao dịch`                      | transaction                     | `description`                                               |
| `Thanh toán dịch vụ - hàng hóa`  | payment for services and goods  | the direction: a debit. Another kind is refused             |
| `Giá trị`                        | value                           | `amount`, `currency`; the comma divides thousands           |
| `Vào lúc`                        | at                              | `date`, the time comes first and the day before the month   |
| `Tại`                            | at                              | `counterpartyName`                                          |

Subject: `Thông báo giao dịch thẻ tín dụng`.

## Gaps

- Refund, cash withdrawal, payment in another currency and movements of an account: no mail found. Searched GitHub, see
  [implementations](../research/implementations-world.md).
- The kinds the bank sends by e-mail, their switch and a page that names the sender: the pages of the bank could not be opened.

## Sources

Read 2026-12-26, [2] to [4] only as search results.

1. <https://github.com/vincent-tg/payment-tracker/blob/328292651050ccc2027ce3b68c682b63819fe4e1/emails/real_email_2.eml>
2. <https://www.vib.com.vn/vn/tin-tuc/khac/thong-bao-nhung-dieu-can-luu-y-khi-giao-dich-the-tin-dung>, an article from 2015
3. <https://www.vib.com.vn/vn/tin-tuc/kinh-doanh/thong-bao-trien-khai-gui-tin-giao-dich-the-td-mien-phi-va-dieu-chinh-sms-bank>, notice of 2022-12-09
4. <https://www.vib.com.vn/vn/the-tin-dung/vib-travel-elite/bieu-phi-va-dieu-kien>
5. DNS answers for `card.vib.com.vn`
