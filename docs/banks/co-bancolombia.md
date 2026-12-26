# Bancolombia (co-bancolombia)

| Fact      | Value                                                                                                                       |
| --------- | --------------------------------------------------------------------------------------------------------------------------- |
| Country   | CO                                                                                                                          |
| Service   | "Alertas y Notificaciones" for people and companies [1][3]; the same alerts come as push from the application [4]           |
| State     | active                                                                                                                      |
| Senders   | `alertasynotificaciones@notificacionesbancolombia.com`, also at `an.notificacionesbancolombia.com` [5]; SPF `-all`, DMARC `p=reject` [6] |
| Languages | Spanish                                                                                                                     |
| Checked   | 2026-12-26                                                                                                                  |

## Switching it on

Sucursal Virtual Personas → Ajustes → Seguridad → Alertas y Notificaciones → Activar, confirmed with the clave dinámica [1].

The bank writes that a request to confirm a transaction comes from `validaciondeseguridad@notificacionesbancolombia.com` [2]. The domain is
the same as for the notices, but such a mail is not about a finished movement.

## Formats

| Format id | Sent when                                       | Body | Attachments | In use       | Evidence   | Sample |
| --------- | ----------------------------------------------- | ---- | ----------- | ------------ | ---------- | ------ |
| `alert`   | credit card purchase, transfer in, transfer out | one sentence | not shown | seen 2026-09 | `real` [5] | [`testdata/co-bancolombia/alert`](../../testdata/co-bancolombia/alert) |
| cash withdrawal, card advance, bill payment, card payment, top-up | kinds of the service, seen only as a search result | unknown | unknown | unknown | none | none, unsupported |
| security check | the client has to confirm a transaction [2] | unknown | unknown | offered 2026 | none | none, unsupported |

### alert

```
Bancolombia: Compraste COP19.917,00 en UBER*RIDES con tu T.Cred *1234, el 17/09/2026 a las 20:43. Si tienes dudas, encuentranos aqui: 6045109095 o 018000931987. Estamos cerca.
Bancolombia: Recibiste una transferencia por $20,000 de PEPITA PEREZ en tu cuenta **0000, el 12/09/2026 a las 13:00. Si tienes dudas, hablemos: 018000931987. Siempre a tu lado.
Bancolombia: Transferiste $5,600.00 desde tu cuenta *0000 a la cuenta *1111111111 el 15/09/26 a las 16:38. ¿Dudas? Llamanos al 018000931987. Estamos cerca.
```

| Text                                | Field                                                                                   |
| ----------------------------------- | --------------------------------------------------------------------------------------- |
| `Compraste`                         | `description`; pending debit                                                            |
| `Recibiste una transferencia`       | `description`; booked credit                                                            |
| `Transferiste`                      | `description`; booked debit                                                             |
| `COP19.917,00`, `$20,000`, `$5,600.00` | `amount`; `$` is read as COP, and the bank uses both number formats                  |
| `en`, `de`                          | `counterpartyName`                                                                      |
| `con tu T.Cred *1234`               | `card`                                                                                  |
| `en tu cuenta`, `desde tu cuenta`   | `account`, last four digits                                                             |
| `a la cuenta`                       | `counterpartyAccount`                                                                   |
| `el 17/09/2026 a las 20:43`         | `date`, day/month/year; the year has two or four digits                                 |

The subject repeats the start of the sentence. There is no balance and no message of the payer.

## Gaps

- A purchase with a debit card and every other kind: only three sentences were seen.
- The list of kinds with their lowest amounts. The bank's old pages now lead to its home page. Of the two asked for at web.archive.org, one
  has no copy (404) and the other did not load (503).
- The bank's pages do not name the sender of the notices.

## Sources

Read 2026-12-26.

1. <https://www.bancolombia.com/centro-de-ayuda/preguntas-frecuentes/inscripcion-alertas-notificaciones>, 2026-07-24
2. <https://www.bancolombia.com/centro-de-ayuda/preguntas-frecuentes/correos-reales-nueva-imagen>, 2026-07-24
3. <https://www.bancolombia.com/centro-de-ayuda/preguntas-frecuentes/no-llegan-alertas-y-notificaciones-canal-negocios>, 2026-07-10
4. <https://www.bancolombia.com/centro-de-ayuda/preguntas-frecuentes/que-son-las-notificaciones-push>, 2026-05-14
5. <https://github.com/felixelgato98/build-day-medellin/blob/c86a77f36fb033a68183f8925eaa3171d20e2393/src/features/gmail/__fixtures__/reales.ts>
6. DNS answers for `notificacionesbancolombia.com`
