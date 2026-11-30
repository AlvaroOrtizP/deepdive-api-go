# Baseline Java de paridad

Fecha de cierre: 2026-11-30.

Este archivo describe el comportamiento **real** de `deepdive-api` que debe usar el
arnés de paridad. `cases.yaml` contiene las expectativas del plan (`expect_status`);
cuando difieren, manda `parity/expected/*.json`.

## Condiciones de captura

| Elemento | Valor |
|---|---|
| Tag congelado | `java-baseline-1.0.2` (local) |
| Commit | `e0221fbbc729040fa8ba1bf4e3567dc962df2a2b` |
| Contrato | SHA-256 `18B4DB9745ED8435E8858B03D85E86FE5AE74A739F7035A74AC39DE21A921C53` |
| Base de datos | PostgreSQL 16 Docker, puerto `55432`, DB `deepdive_parity` |
| Esquema | 17 migraciones + `seed_parity.sql` vía `docker-entrypoint-initdb.d` |
| Java | `boot-2.0.0.jar`, puerto `8081`, `SPRING_FLYWAY_ENABLED=false` |
| Seguridad | `SECURITY_ENABLED=true`, `LOCAL_AUTH_BYPASS=false`, `JWT_COOKIE_DOMAIN=localhost` |
| Supabase | `http://localhost:54321` con clave dummy local; no hay Storage real |

## Resultado de la verificación

- 47 casos x 3 identidades, con variantes: **240 corridas** (80 por identidad).
- Dos capturas completas, cada una con **BD recreada y JVM reiniciada**.
- `parity/expected/` vs `parity/verify/`: **240/240 instantáneas idénticas**, 0 diferencias.

Es obligatorio reiniciar la JVM entre capturas: el limitador de `/auth/login` guarda
los intentos en memoria y una segunda captura sobre la misma JVM cambia
`auth_login.admin.happy` de 401 a 429.

## Desviaciones frente a `expect_status`

`capture.py --strict` marca **134 corridas** donde el estado real no coincide con la
expectativa del plan. No son fallos del arnés: son comportamientos del baseline.

### 1. Anónimo: 403 vacío en todas las rutas protegidas

Spring redirige al dispatch de `/error`, que queda sin autenticación porque
`JwtAuthenticationFilter` también aplica ahí. Resultado: `403`, `body: null` y solo
`cache-control: no-cache, no-store, max-age=0, must-revalidate`.

Afecta a `create_dive_day`, `get_dive_day`, listados, `get_version`, `get_baits`,
`windwu/*`, `auth_me`, `auth_logout`, etc. La decisión D6 del plan mantiene este
comportamiento en Go.

### 2. Rutas sin controlador también devuelven 403, no 501

`/gestor/`, `/gestor/upload` y `GET /api/images/{filename}` devuelven `403` vacío para
anónimo, usuario y administrador. El plan decide D10 devolver `501` en Go: es una
desviación intencionada documentada, no un objetivo de paridad estricta.

### 3. Excepciones sin handler => 403 vacío

Igual que el caso 1: la excepción se despacha a `/error` y el filtro JWT la rechaza.
Ejemplos observados en los logs:

| Caso | Causa real | Estado esperado en el plan | Estado baseline |
|---|---|---|---|
| `*_list_get.bad_sort` | `Sort.Direction.INVALID` | 500 | 403 |
| `create_fishing.invalid_time`, `create_fishing_day.invalid_time` | `InvalidTimeFormatException` | 500/400 | 403 |
| `get_fish_details.missing_id` | `EntityNotFoundException: Fish not found` | 500 | 403 |
| `edit_fishing.happy` | `NullPointerException` en `InEditFishingModel.caught()` | 200 | 403 |
| `delete_fishing.happy` | `NonUniqueResultException` (3 resultados) | 200 | 403 |

Q3-Q6 del plan corrigen estos casos a 4xx en Go; se anotarán como desviaciones
intencionadas.

### 4. `/auth/login`

| Variante | Estado real | Cuerpo |
|---|---|---|
| `happy` (`unknown-user`) | 401 | error JSON de login fallido |
| `empty_body` | 403 | vacío; dispatch a `/error` |
| `rate_limited` (`rate-limit-probe`, 6 intentos) | 429 | `{"error":"Too many login attempts. Try again later.","retryAfter":<retry-after>}` |

`retryAfter` y la cabecera `Retry-After` se normalizan a `<retry-after>`. La ventana
es de 15 minutos y el bloqueo de 30 minutos, en memoria.

### 5. Estados dependientes del orden y del estado de la BD

| Caso | Estado real | Causa |
|---|---|---|
| `create_fish.user.happy` | 201 | crea `Baseline Fish` en `RIA` |
| `create_fish.admin.happy` | 404 | `DuplicateFishNameException` porque el caso `user` ya lo creó |
| `delete_dive_day.user.happy` | 200 | borra el dive day creado por `user` |
| `delete_dive_day.admin.happy` | 404 | ya no existe |
| `edit_fishing_day_catch.admin.happy` | 409 | conflicto de integridad |
| `create_geographical_location.admin.happy` | 409 | nombre/site duplicados |
| `edit_geographical_location.admin.happy` | 409 | nombre/site duplicados |
| `delete_fishing.user.happy`, `delete_fishing.admin.happy` | 403 | excepción no manejada (case 3) |

La captura debe ejecutar las corridas en el orden de `cases.yaml` y sobre una BD
recién sembrada.

### 6. Imágenes

`upload_image` exige query params `type` y `name` y `Accept: text/plain`.

| Identidad | Estado real | Cuerpo |
|---|---|---|
| anónimo | 403 | vacío |
| usuario | 403 | vacío |
| administrador | 500 | `Error al subir la imagen` |

El 500 de administrador es el comportamiento aceptado del baseline porque Supabase
es un dummy local. `GET /api/images/{filename}` da 403 para todos.

### 7. Autenticación auxiliar

| Caso | anónimo | usuario | admin |
|---|---|---|---|
| `auth_refresh` | 401 | 401 | 401 |
| `auth_change_password` | 403 | 403 | 403 |
| `auth_me` | 403 | 200 | 200 |
| `auth_logout` | 403 | 200 | 200 |

## Uso del arnés

Los tokens se generan en memoria con `parity/jwt_tokens.py`; no se imprimen ni se
guardan. No hace falta rellenar `PARITY_USER_TOKEN` ni `PARITY_ADMIN_TOKEN`.

```bash
# Capturar contra Java
python parity/jwt_tokens.py capture --base-url http://localhost:8081

# Comparar contra el baseline
python parity/jwt_tokens.py check --base-url http://localhost:8081

# Ver desviaciones respecto al plan
python parity/jwt_tokens.py capture --base-url http://localhost:8081 --strict
```

En Windows no hay `make`; usar los comandos directos equivalentes descritos en
`README.md`.
