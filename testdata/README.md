# Samples

`testdata/<bank>/<format>/<case>` is a pair of files:

- `<case>.eml`, the whole message, when the source shows headers or MIME parts;
  `<case>.txt`, the decoded body in UTF-8, when it shows only the text
- `<case>.json`, where the sample comes from and what the parser must return

```json
{
    "evidence": "real",
    "source": "https://github.com/owner/repo/blob/<sha>/path/to/fixture.txt",
    "seen": "2015",
    "notes": "optional: what this case is here for",
    "transactions": [
        {
            "status": "booked",
            "amount": "-1243.29",
            "currency": "EUR",
            "originalAmount": "-1456.00",
            "originalCurrency": "USD",
            "date": "2015-01-16T12:11:00+01:00",
            "account": "SK3112000000198742637541",
            "card": "456712******1234",
            "counterpartyAccount": "SK9611000000002918599669",
            "counterpartyName": "Jozef Mrkvička",
            "counterpartyBank": "TATRSKBX",
            "vs": "1234567890",
            "ss": "9087654321",
            "ks": "0308",
            "reference": "/VS1234567890/SS9087654321/KS0308",
            "message": "text for the beneficiary",
            "description": "what the bank calls the movement",
            "bankReference": "100000000001",
            "balance": "142.11",
            "availableBalance": "142.11"
        }
    ]
}
```

| Field          | Rule                                                                                          |
| -------------- | --------------------------------------------------------------------------------------------- |
| `evidence`     | `real`, `published` or `inferred`, see `AGENTS.md`                                            |
| `source`       | permalink; for a private mailbox the words `private mailbox`                                  |
| `seen`         | year or date the format was in use, as close as the source tells                              |
| `notes`        | what this case is here for, what was replaced                                                 |
| `transactions` | the movements, fields and rules in [docs/spec.md](../docs/spec.md#movement)                   |
| `error`        | instead of `transactions`: `unknown format` for a mail of the bank that is no notice, such as an advert |

A mail in a known format that reports no movement (a sign-in, a bare balance) has `"transactions": []`.

`trap-*` cases hold text of the other side that imitates the bank. The files keep the exact bytes of the mail, see `.gitattributes`.
