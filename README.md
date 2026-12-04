# deepdive-api-go

Migración de `deepdive-api` (Java 17 / Spring Boot 3.2.3) a Go siguiendo el plan
`deepdive-doc/PLAN-migracion-api-go.md`. El stack objetivo replica `centimo-back-api`.

## Estado actual

**Fases 0 a 8 cerradas.** Quedan pendientes las fases 9 a 15 del plan.

| Fase | Resultado |
|---|---|
| 0 — Baseline y arnés | 47 casos x 3 identidades = 240 corridas; dos capturas con BD y JVM reiniciadas, 240/240 idénticas. Desviaciones en `parity/BASELINE.md`. |
| 1 — Esqueleto Go | Configuración, `migrate.Up`, pool pgx, `slog` JSON, `http.Server` con shutdown graceful, `/health` 200 vacío y `/version` `1.0.2`. |
| 2 — Contrato y generación | 41 operaciones generadas con `oapi-codegen`, `handler.Server` con `api.Unimplemented` (501/D10), router sin prefijo `/api/v1`. Generación idempotente. |
| 3 — Dominio y errores | Enums con los valores del SQL/contrato, errores centinela con los mensajes literales de Java, `apierr.Write`, modelos de dominio, `Validator`, `FishFieldNormalizer` y `CatchVisibilityHelper` con tests unitarios. |
| 4 — Puertos | 40 puertos driving y 12 driven con las firmas exactas de Java, tipos `Page`/`PageRequest`, esqueletos `CreateDiveDay` y `DiveDayAdapter` con aserciones de compilación. |
| 5 — Casos de uso | 40 casos de uso portados (el inventario real de Java tiene 40, no 39): configuración, geolocalización, días de buceo y pesca, capturas, peces, avistamientos, mareas, imágenes y viento. Tests por caso y ramas de error con 95.5 % de cobertura de sentencias. |
| 6 — Adaptadores PostgreSQL | 11 adaptadores driven con `pgx` sobre una interfaz `Querier`, helper `WithTx`, traducción de SQLSTATE a errores centinela y mapeo fiel de Java (fechas `null/null/null`, `removeDashes`, colecciones y nulos). Tests unitarios de helpers y de integración (filtros, orden, paginación, claves compuestas y rollback) condicionados a `TEST_DATABASE_URL`; 88.7 % de cobertura del paquete con integración. |
| 7 — Migraciones goose | Una sola migración `00001_baseline_schema.sql` que reproduce el estado final de Flyway V1..V11, idempotente sobre base vacía, base migrada y base parcial. Sin el `UPDATE ... SET = 1` de V4.3, con restricciones guardadas por nombre, semillas `ON CONFLICT DO NOTHING` y soporte de los nombres de cebo en UTF-8 o Latin-1. `pg_dump --schema-only` idéntico entre los tres escenarios y datos existentes intactos. |
| 8 — Handlers HTTP | Handlers por dominio en `internal/driving/handler`, router chi sin prefijo, `/version` y `/v3/api-docs` embebido. DTOs de respuesta propios sin `omitempty` para conservar todos los campos (incluidos `null`), visibilidad de capturas y paridad de viento. Validación manual de campos `required` con `400 {"message":...}` (D5/Q2); `configuration` queda sin validar por Q7. `gestor_*` e imágenes siguen en `501` (D10). |

Tag local del baseline: `java-baseline-1.0.2` sobre
`e0221fbbc729040fa8ba1bf4e3567dc962df2a2b` (no pusheado).

## Estructura

```text
api/
├── swagger.yaml              copia literal del contrato (SHA-256 18b4db97…)
├── oapi-codegen.yaml         modelos -> internal/api/models.gen.go
└── oapi-codegen-server.yaml  servidor chi -> internal/api/server.gen.go
cmd/api/main.go               arranque y ensamblaje de dependencias
internal/
├── api/                      tipos e interfaz generados (no editar a mano)
├── config/                   entorno + .env sin sobrescribir variables
├── driving/                  router, handlers y middleware
├── migrate/                  goose sobre el FS embebido en migrations/
├── application/domain/       model, enum, errs y validator (Fase 3)
├── application/port/         40 puertos driving y 12 driven (Fase 4)
├── application/usecase/      40 casos de uso y tests (Fase 5)
└── driven/postgres/          11 adaptadores PostgreSQL y tests de integración (Fase 6)
migrations/                   00001_baseline_schema.sql (Fase 7, D9)
parity/                       arnés de paridad de la Fase 0
```

## Arrancar la API Go

Con Docker (levanta `app-db` en `55433` y la API en `8080`):

```powershell
docker compose up -d --build app-db api
docker compose logs -f api
```

Sin Docker: copiar `.env.example` a `.env`, ajustar lo necesario y ejecutar:

```powershell
go run ./cmd/api
```

Si no hay `URL`, la API arranca sin migraciones ni pool y sirve igualmente
`/health` y `/version`. Con `URL` configurada, aplica goose y hace `Ping` antes
de escuchar.

Rutas disponibles ahora:

| Grupo | Rutas |
|---|---|
| Sistema | `GET /health`, `GET /version` (200 con `"1.0.2"` y `application/json`), `GET /v3/api-docs` |
| Peces | `GET /fish`, `POST /fish`, `GET /fish/{id}`, `POST /fish/edit` |
| Pesca | `POST /fishing`, `GET /fishing/{id}`, `POST /fishing/edit`, `POST /fishing/delete` |
| Días de buceo | `POST /dailyDiving`, `GET /dailyDiving/{id}`, `PUT /dailyDiving/{id}`, `DELETE /dailyDiving/{id}`, `GET /dailyDiving/byYear/{year}`, `GET /dailyDiving/list` |
| Días de pesca | `POST /fishingDay`, `GET /fishingDay/{id}`, `DELETE /fishingDay/{id}`, `GET /fishingDay/byYear/{year}`, `GET /fishingDay/list` |
| Capturas | `POST /fishingDay/catch`, `GET /fishingDay/catch/{id}`, `POST /fishingDay/catch/edit`, `POST /fishingDay/catch/delete` |
| Configuración | `GET /configuration`, `GET /configuration/list`, `POST /configuration`, `PUT /configuration/{id}`, `DELETE /configuration/{id}` |
| Geografía y cebos | `GET /geographicalLocation`, `POST /geographicalLocation`, `POST /geographicalLocation/edit`, `POST /geographicalLocation/delete`, `GET /bait` |
| Viento | `POST /windwu/data/week`, `POST /windwu/data/week/summary` |
| Aún no portadas | `GET/PUT /gestor/`, `GET /api/images`, `POST /api/images/upload` responden `501` (D10) |

`GET /api/v1/health` da `404`: el contrato no usa prefijo `/api/v1`.

## Comandos de verificación (Windows, sin `make`)

`make` no está instalado en este entorno. Los equivalentes directos son:

```powershell
go tool oapi-codegen -config api/oapi-codegen.yaml api/swagger.yaml
go tool oapi-codegen -config api/oapi-codegen-server.yaml api/swagger.yaml
gofmt -w .
go vet ./...
go test ./...
go build -o bin/api.exe ./cmd/api
```

El `make generate` está disponible para entornos con GNU Make. Los targets
`make build`, `make test`, `make vet`, `make docker-up` y los de paridad
(`parity-baseline`, `parity-check`, `parity-strict`, `parity-selftest`) también
siguen ahí.

Los tests de integración de `internal/driven/postgres` solo se ejecutan si
`TEST_DATABASE_URL` apunta a una base alcanzable; sin la variable se omiten.

```powershell
docker compose up -d --wait parity-db
$env:TEST_DATABASE_URL='postgres://deepdive:deepdive@localhost:55432/deepdive_parity?sslmode=disable'
go test ./internal/driven/postgres/ -count=1
```

## Arnés de paridad

Los tokens se generan en memoria con `parity/jwt_tokens.py`; no se imprimen ni
se guardan. La JVM de referencia se arranca en `8081` contra `parity-db` en
`55432`.

```powershell
python parity/sync_contract.py
python parity/selftest.py
python parity/jwt_tokens.py check --base-url http://localhost:8081
```

`capture.py --strict` marca 134 desviaciones frente a `expect_status`: son el
comportamiento real del baseline, no fallos del arnés. `parity/expected/*.json`
manda sobre `expect_status`. Ver `parity/BASELINE.md`.

## Decisiones aplicadas hasta ahora

- El contrato no se edita. Si cambia, se cambia primero en `deepdive-api` y se
  sincroniza con `python parity/sync_contract.py`.
- No hay prefijo `/api/v1`. Las 41 operaciones del contrato se montan en la
  raíz; `/version` ya existe y `/auth/*` se añadirá en la Fase 9.
- `/version` mantiene la paridad de Java: JSON string `"1.0.2"` con
  `Content-Type: application/json`, no `text/plain`.
- D5/Q2: los fallos de validación devuelven `400 {"message":...}`. Se validan
  los campos `required` del contrato por presencia en el JSON (un `null` o un
  string vacío cuentan como ausencia); `configuration` no valida por Q7.
- D10: las operaciones generadas sin implementar devuelven `501`, aunque Java
  devuelva `403` vacío. Q3-Q6 y el resto de desviaciones se aplican ya o están
  documentadas en `parity/BASELINE.md`; las de autenticación llegan en Fase 9.
- D13: los errores de datos/tiempo/formato que en Java acababan en `500` o `403`
  se devuelven como `400`/`404`. Es una corrección intencionada.
- D9: una sola migración goose (`00001_baseline_schema.sql`); `migrate.Up` la
  aplica al arrancar cuando hay `URL`.
