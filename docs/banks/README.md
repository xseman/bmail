# Formats

Evidence: **real** is a mail that the bank sent, with its values replaced; **published** is an example printed by the bank or by an
invoicing service; **inferred** is rebuilt from the patterns of another parser, so try it on your own mail first. The link says how to switch
the notices on.

| Bank                                                     | Format                                        | What it is                                              | Evidence  | Seen       |
| -------------------------------------------------------- | --------------------------------------------- | ------------------------------------------------------- | --------- | ---------- |
| [Tatra banka](sk-tatrabanka.md)                          | `bmail`                                       | movement on an account                                  | real      | 2026       |
|                                                          | `bmail-savings`                               | movement on a savings account                           | inferred  | 2026       |
|                                                          | `bmail-credit-card`, `bmail-credit-card-bill` | credit card payment, `pending`; repayment; monthly bill | inferred  | 2026       |
|                                                          | `cardpay`                                     | card payment in a shop, `pending`                       | real      | 2024       |
|                                                          | `comfortpay`                                  | the same with a stored card                             | real      | 2016       |
|                                                          | `tatrapay`                                    | bank transfer in a shop                                 | real      | 2019       |
|                                                          | `statement`                                   | settlement of card payments, decrypted                  | real      | 2019       |
| [ČSOB SK](sk-csob.md)                                    | `info24`                                      | SEPA payment                                            | real      | 2019       |
| [Slovenská sporiteľňa](sk-slsp.md)                       | `notification`                                | credit, decrypted                                       | real      | 2019       |
|                                                          | `sporopay`                                    | bank transfer in a shop                                 | real      | 2019       |
| [VÚB](sk-vub.md)                                         | `eplatby`                                     | bank transfer in a shop, decrypted                      | real      | 2020       |
|                                                          | `notice`                                      | credit                                                  | real      | 2015       |
| [finby, TrustPay](sk-trustpay.md)                        | `notification`                                | gateway, bank transfer or card payment                  | published | 2026       |
| [Air Bank](cz-airbank.md)                                | `notice`                                      | movement or balance                                     | real      | 2026       |
|                                                          | `notice-card`                                 | card payment, `pending`                                 | inferred  | 2026       |
| [Česká spořitelna](cz-ceskasporitelna.md)                | `notice`                                      | movement or balance                                     | real      | 2026       |
|                                                          | `card`                                        | card payment, `pending`                                 | real      | 2026       |
| [Comgate](cz-comgate.md)                                 | `payment`, `refund`                           | gateway, `pending`                                      | published | 2024, 2022 |
| [Creditas](cz-creditas.md)                               | `notice`                                      | movement                                                | real      | 2026       |
|                                                          | `notice-hold`                                 | card payment, `pending`                                 | real      | 2026       |
| [ČSOB CZ](cz-csob.md)                                    | `notice`                                      | movement or balance, Moje info                          | real      | 2026       |
|                                                          | `ceb-info`                                    | movements, CEB for companies                            | real      | 2026       |
|                                                          | `order`                                       | accepted order, `pending`                               | inferred  | 2026       |
| [Fio](cz-fio.md)                                         | `notice-full`                                 | movement, the second of the three texts                 | real      | 2026       |
|                                                          | `notice-short`, `notice-balance`              | credit, the other two texts                             | published | 2025       |
|                                                          | `notice-legacy`                               | movement, the older text                                | real      | 2026       |
| [Komerční banka](cz-kb.md)                               | `kb-plus`                                     | credit, KB+                                             | real      | 2026       |
|                                                          | `notice`                                      | movements, MojeBanka                                    | inferred  | 2026       |
| [mBank CZ](cz-mbank.md)                                  | `daily-table`                                 | movements of a day, an attachment                       | real      | 2026       |
| [MONETA](cz-moneta.md)                                   | `notice`                                      | movement                                                | real      | 2026       |
| [Raiffeisenbank](cz-raiffeisenbank.md)                   | `notice`                                      | movement                                                | real      | 2026       |
|                                                          | `notice-card`                                 | card payment                                            | real      | 2026       |
| [UniCredit CZ](cz-unicredit.md)                          | `notice`                                      | movement; the mail does not print its direction         | real      | 2026       |
| [mBank PL](pl-mbank.md)                                  | `attachment-2026`, `attachment-2021`          | movements of a day, an attachment                       | real      | 2026, 2021 |
| [PKO BP](pl-pkobp.md)                                    | `table`, `card`                               | movement or hold                                        | real      | 2026       |
| [Sparkasse](de-sparkasse.md)                             | `umsatzwecker`                                | movement, Germany                                       | real      | 2026       |
| [Postbank BG](bg-postbank.md)                            | `card`                                        | card payment, `pending`                                 | real      | 2026       |
| [RBC](ca-rbc.md)                                         | `alert`                                       | movement, Canada                                        | real      | 2025       |
| [Bancolombia](co-bancolombia.md)                         | `alert`                                       | movement, Colombia                                      | real      | 2026       |
| [SMBC](jp-smbc.md)                                       | `account`                                     | movement on an account, Japan                           | real      | 2026       |
| [SMBC Card](jp-smbccard.md)                              | `debit`, `credit`                             | card payment, `pending`, Japan                          | real      | 2026       |
| [Yucho](jp-yucho.md)                                     | `debit`                                       | card payment, `pending`, Japan                          | real      | 2026       |
| [DBS](sg-dbs.md), [Trust](sg-trust.md), [UOB](sg-uob.md) | `alert`                                       | movement, Singapore                                     | real      | 2026       |
| [OCBC](sg-ocbc.md)                                       | `account`, `card`                             | movement, Singapore                                     | real      | 2026       |
| [Citi SG](sg-citi.md), [HSBC SG](sg-hsbc.md)             | `card`                                        | card payment, `pending`, Singapore                      | real      | 2026       |
| [MariBank](sg-maribank.md)                               | `card`                                        | card payment, `pending`, or its repayment, Singapore    | real      | 2026       |
| [KBank](th-kbank.md)                                     | `kplus`                                       | outgoing payment, Thailand                              | real      | 2026       |
| [VIB](vn-vib.md)                                         | `card`                                        | card payment, `pending`, Vietnam                        | real      | 2026       |

Not read, because nobody has shown the mail: account statements by e-mail, and the notices of [Fio SK](sk-fio.md),
[Prima banka](sk-primabanka.md), [UniCredit SK](sk-unicredit.md), 365.bank and mBank SK
([other Slovak banks](sk-none.md)), [Citfin](cz-citfin.md) and [other Czech banks](cz-none.md). If you have
one, replace its values as [testdata/README.md](../../testdata/README.md) says and add it as a sample.
