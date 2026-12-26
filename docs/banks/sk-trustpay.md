# TrustPay, finby (sk-trustpay)

| Fact           | Value                                                                                     |
| -------------- | ----------------------------------------------------------------------------------------- |
| Country, codes | SK, code 9952, BIC TPAYSKBX [1]                                                           |
| Service        | payment gateway with merchant accounts; "wire" and "card" notifications by URL or e-mail [2] |
| State          | active under the name finby; `trustpay.eu` leads to its site [3]                           |
| Senders        | not named by the documentation, only the IP address of its server [2]; the library takes `finby.eu`, `finby.com` and `trustpay.eu`, whose SPF records are the same: `inferred` [4] |
| Languages      | none, the body is JSON                                                                    |
| Checked        | 2026-12-26                                                                                |

finby is a gateway with an account of its own. `booked` here means booked on the merchant's finby account, not in the merchant's bank.

## Switching it on

finby Merchant Portal → technical settings → notification e-mail [2].

## Formats

| Format id | Sent when                                                | Body               | Attachments | In use       | Evidence    | Sample |
| --------- | -------------------------------------------------------- | ------------------ | ----------- | ------------ | ----------- | ------ |
| `notification` | a bank transfer ("wire") or a card payment was announced, authorised or finished [2] | text/plain, JSON | none named | offered 2026 | `published` [2], `inferred` for code 2 | [`testdata/sk-trustpay/notification`](../../testdata/sk-trustpay/notification) |

The documentation prints the body, not the subject. Values here are synthetic:

```
{
 "AccountId":4100000001,
 "Type":"CRDT",
 "Amount":6.00,
 "Currency":"EUR",
 "Reference":"1234567890",
 "ResultCode":0,
 "PaymentId":"177001",
 "Signature":"C4FF…0334",
 "CounterAccount":"SK6299520000002100000017",
 "CounterAccountName":"TestAccount"
}
```

| Key                  | Field                                                                                   |
| -------------------- | --------------------------------------------------------------------------------------- |
| `AccountId`          | number of the merchant's account or project at finby, not an IBAN                       |
| `Type`               | `CRDT` or `DBIT`, the sign of `amount`                                                  |
| `Amount`, `Currency` | `amount` with a dot, `currency`; the customer can send another sum than was asked       |
| `Reference`          | `reference`, given by the merchant; can be missing                                      |
| `PaymentId`, for a card `PaymentRequestId` | `bankReference`                                                    |
| `CounterAccount`, `CounterAccountName` | `counterpartyAccount`, `counterpartyName`; can be missing             |
| `CardMask`           | `card`, only for a card: the masked number or its last four digits                       |
| `OrderId`, `CardId`, `CardExpiration`, `AuthNumber`, `Signature` | not in the model; the signature is HMAC-SHA256   |

In the example of a transfer the account, the amount and the result are JSON numbers, in the one of a card payment all values are strings. Both
are read. A name that stands twice is an error.

| `ResultCode` | Meaning [2]                                                                        | Status    |
| ------------ | ---------------------------------------------------------------------------------- | --------- |
| 0            | credited to the merchant's account                                                 | `booked`  |
| 2            | announced: "there is no guarantee" that the money comes                            | `pending` |
| 3            | authorised; a wire payment gets another mail with 0, a card payment **does not**   | `pending` |
| 4            | received and still processed, another mail with 0 follows                          | `pending` |
| 5            | card authorised, not captured                                                      | `pending` |

The other codes are errors that the documentation sends to the customer's browser or the API, not to the merchant's mail. Such a mail is refused.

## Gaps

- Subject and sender. Searched: the documentation, the home page of finby, one web search, GitHub code search. A mail from another domain
  ends as an unknown sender.
- Whether the live mail equals the example.
- A debit (`DBIT`) has no example.

## Sources

Read 2026-12-26.

1. <https://www.primabanka.sk/preview-file/prevodnik-identifikacnych-kodov-bank-18-5-2026-8255.pdf>
2. <https://doc.finby.eu/>, "Payment notifications" and "Result codes", no date; the same text is on <https://doc.trustpay.eu/>
3. <https://www.finby.com/>
4. DNS answers for `finby.eu`, `finby.com` and `trustpay.eu`
