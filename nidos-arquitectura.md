# Nidos backend: stack, arquitectura y plan

API para reservar espacios y servicios en coworkings. Sirve para practicar Go.

Es un proyecto independiente. La web es otro proyecto, en `poc_coworking/web`, con su propio documento.

## 1. Alcance

**Datos de prueba**

| Coworking | Sedes | Admin |
|---|---|---|
| Manuela Valdez | 2 | `admin.manuela@nidos.test` |
| Mergamino | 1 | `admin.mergamino@nidos.test` |
| Takuba Cafe | 3 | `admin.takuba@nidos.test` |

Además: `member@nidos.test` (activo) y `blocked@nidos.test` (bloqueado). La contraseña de los usuarios de prueba se define en `.env` (`SEED_PASSWORD`).

**Reglas de reserva**

- Las reservas empiezan en hora exacta y duran de 1 a 8 horas completas.
- No se puede reservar en el pasado ni la hora en curso.
- Se puede reservar hasta el día hoy + 30, en la zona de la sede.
- Solo los miembros reservan.
- Un miembro puede tener reservas a la misma hora en espacios distintos.
- La reserva debe quedar dentro del horario de atención de la sede.
- No puede haber dos reservas activas del mismo espacio a la misma hora.
- Un miembro solo puede ver y cancelar sus propias reservas. Una reserva ajena responde `403`.
- Un miembro puede cancelar hasta un minuto antes de la hora reservada.
- Cancelar no borra: la reserva pasa de `active` a `cancelled`.

**Reglas de precios**

- Cada espacio tiene un precio por hora.
- Cada sede define sus servicios. Cada servicio tiene un precio por unidad y en cada reserva se piden de 1 a 10 unidades.
- `total_price` = precio por hora × horas + suma de (precio por unidad × cantidad) de cada servicio.
- Todos los precios están en dólares (USD) y se guardan como enteros en centavos.
- El pago se hace en la sede. La app solo calcula y muestra el total.
- La reserva guarda los precios vigentes al crearse. Cambiar un precio no altera reservas anteriores.
- Los servicios se pueden cambiar hasta un minuto antes del inicio. Los que ya estaban conservan su precio; los nuevos usan el actual.
- Un servicio desactivado que ya estaba en la reserva se puede mantener o reducir, no aumentar.
- Un servicio solo se puede reservar con un espacio de su misma sede.

**Reglas de sedes y administración**

- Cada sede tiene una zona horaria (nombre IANA). Las horas y las fechas se interpretan en esa zona.
- Cada sede define su hora de apertura y de cierre, en horas exactas e iguales todos los días. En los datos de prueba: 08:00 a 20:00.
- Cada admin gestiona únicamente su coworking.
- Borrar un espacio o un servicio lo desactiva: deja de ofrecerse y las reservas existentes se conservan. Su admin lo sigue viendo y puede reactivarlo; para editarlo o cambiar su foto, primero hay que reactivarlo.
- El admin puede cancelar las reservas de su coworking mientras no hayan terminado, incluso en curso. La reserva guarda quién canceló (`cancelled_by`: `member` o `admin`).

**Reglas de acceso**

- El registro siempre crea un miembro. El rol nunca se toma de la petición.
- El registro pide nombre (1 a 50 caracteres), correo y contraseña, y deja la sesión iniciada.
- La contraseña tiene entre 8 y 20 caracteres.
- El correo no distingue mayúsculas.
- Un usuario bloqueado no puede iniciar sesión ni usar la API, aunque tenga un token anterior.

**Escenarios de error al iniciar sesión**

| Caso | HTTP | `code` | `message` |
|---|---|---|---|
| Contraseña incorrecta o correo inexistente | `401` | `INVALID_CREDENTIALS` | Invalid email or password |
| Usuario bloqueado con contraseña correcta | `403` | `USER_BLOCKED` | Your account is blocked. Contact support. |

El bloqueo se revisa después de la contraseña, para no revelar el estado de una cuenta a terceros. La tabla `users` necesita la columna `status` (`active` o `blocked`).

**Comprobante con QR**

- Cada reserva tiene un código de verificación aleatorio (`crypto/rand`), imposible de adivinar.
- El QR contiene un enlace a la página de verificación de la web: `{PUBLIC_WEB_URL}/verify/{code}`.
- La API entrega el QR como imagen PNG, solo al dueño de la reserva.
- La verificación es pública: con el código se obtiene sede, espacio, horario y estado actual, sin datos personales.

## 2. Stack

| Área | Tecnología |
|---|---|
| Backend | Go 1.27 con `net/http` |
| Acceso a datos | `database/sql`, sin ORM |
| Bases de datos | PostgreSQL 18 o SQLite |
| Drivers | `pgx` y `modernc.org/sqlite` |
| Autenticación | JWT HS256 (`crypto/hmac`) y contraseñas con `crypto/pbkdf2` |
| Código QR | `github.com/yeqown/go-qrcode/v2` (la librería estándar no genera QR) |
| Configuración | Variables de entorno (`.env`) |
| Entorno | Docker Compose |
| Pruebas | `testing`, `httptest` |

La versión de Go debe ser la misma en `go.mod` y en la imagen de Docker.

**Autenticación**

- El token dura 8 horas. El secreto va en `JWT_SECRET`, obligatorio y de al menos 32 caracteres.
- Registro (`201`) y login (`200`) responden `{"token", "user"}`. `user`, igual que en `/me`, tiene `id`, `name`, `email`, `role` y, en los admins, `coworking_id`.
- El JWT hecho a mano es para aprender. En producción conviene una librería probada.
- Al verificar un token: aceptar solo `HS256`, comparar la firma con `hmac.Equal` y revisar `exp`. El secreto viene del entorno.
- Contraseñas: PBKDF2 con SHA-256, 600 000 iteraciones, sal aleatoria por usuario y comparación en tiempo constante.
- Si el correo no existe, se calcula igualmente un hash, para que el tiempo de respuesta no lo delate.

## 3. Arquitectura

Un solo servicio, organizado por funcionalidad y con capas dentro de cada una.

```text
Cliente -> HTTP/JSON -> handler -> service -> repository -> PostgreSQL | SQLite
```

```text
backend/
  docker-compose.yml
  cmd/
    api/main.go
    seed/main.go
  internal/
    platform/
      config/
      database/
        migrations/
          postgres/
          sqlite/
      httpx/
      storage/
    health/
    auth/
    coworking/
    space/
    addon/
    booking/
      model.go
      handler.go
      service.go
      repository.go
```

**CORS:** la web corre en otro origen. La API permite solo el origen definido en `CORS_ALLOWED_ORIGIN`, con la cabecera `Authorization`.

## 4. Capas y responsabilidades

| Capa | Responsabilidad | No debe |
|---|---|---|
| `handler` | Leer la petición, validar el formato, llamar al service y responder con el código HTTP | Tener SQL ni reglas de negocio |
| `service` | Aplicar las reglas de negocio y los permisos | Conocer HTTP ni SQL |
| `repository` | Consultar y guardar datos, manejar transacciones | Decidir reglas de negocio |
| `model` | Definir estructuras y errores del dominio | Depender de otras capas |
| `platform/config` | Leer y validar las variables de entorno | Tener lógica de negocio |
| `platform/database` | Abrir la conexión y aplicar migraciones | Conocer las funcionalidades |
| `platform/storage` | Guardar y leer archivos en disco | Conocer las funcionalidades |
| `platform/httpx` | Respuestas JSON, errores y middleware genérico (logs, recuperación, CORS) | Tener reglas de negocio |
| `auth` (middleware) | Verificar el token y consultar `status`, rol y coworking del usuario en cada petición | Confiar solo en los datos del token |
| `cmd/api/main.go` | Crear las piezas y conectarlas | Tener lógica |
| `cmd/seed/main.go` | Cargar los datos de prueba | Ejecutarse en producción |

**Excepción controlada:** la verificación de cruces vive en el `repository`, dentro de la misma transacción que inserta la reserva.

**Reloj:** el `service` recibe la función que da la hora actual (`now`). Así las pruebas de las reglas de tiempo no dependen del momento en que se ejecutan.

**SOLID en la práctica**

- **S:** cada archivo tiene un solo motivo de cambio.
- **O:** una funcionalidad nueva es un paquete nuevo.
- **L:** el repositorio real y el falso cumplen el mismo comportamiento.
- **I:** interfaces pequeñas, definidas por quien las usa.
- **D:** el `service` depende de una interfaz; `main.go` inyecta la implementación.

**Para evitar sobreingeniería:** sin ORM, sin framework de inyección y sin interfaces que no se necesiten.

## 5. Datos

```text
coworkings 1-N branches 1-N spaces   1-N bookings N-1 users
                  branches 1-N services 1-N booking_services N-1 bookings
users (admin) N-1 coworkings
```

| Tabla | Columnas que sostienen las reglas |
|---|---|
| `users` | `name`, `email` único en minúsculas, `password_hash`, `role` (`member`, `admin`), `status`, `coworking_id` (solo admins) |
| `coworkings` | `name` |
| `branches` | `name`, `address`, `timezone`, `opening_hour`, `closing_hour` |
| `spaces` | `name`, `type` (`desk`, `meeting_room`, `private_office`), `description`, `capacity`, `price_per_hour`, `active`, `image_file` |
| `services` | `name`, `description`, `price`, `active` |
| `bookings` | `starts_at`, `ends_at`, `status`, `price_per_hour`, `total_price`, `verification_code` único, `cancelled_by` |
| `booking_services` | `quantity`, `unit_price` |

- `DB_DRIVER` elige `postgres` o `sqlite`.
- Los identificadores son enteros automáticos.
- Las fechas se guardan como segundos Unix (`BIGINT`) en ambos motores.
- Cada motor tiene sus migraciones. Van dentro del binario, se aplican al arrancar y quedan en la tabla `schema_migrations`.
- Los datos de prueba no van en las migraciones: los carga `cmd/seed`, que borra los datos y los vuelve a cargar, y genera los hashes de las contraseñas. En Docker: `docker compose run --rm seed`. Cada sede tiene tres espacios: Hot desk, Meeting room y Private office.
- La imagen de Docker necesita las zonas horarias. Se pueden incluir en el binario importando `time/tzdata`.
- Las consultas usan `$1`, `$2`, que funcionan en ambos motores: hay un solo `repository` para los dos.
- Las pruebas de `repository` usan SQLite y, si existe `TEST_DATABASE_URL`, también PostgreSQL.
- SQLite usa una sola conexión y activa las llaves foráneas. Dentro de una transacción, todas las consultas deben usar esa transacción.

**Cruces en PostgreSQL**

Verificar e insertar en una transacción no basta con el aislamiento por defecto: dos peticiones simultáneas pueden pasar ambas. La protección es una restricción de exclusión:

```sql
CREATE EXTENSION IF NOT EXISTS btree_gist WITH SCHEMA public;

ALTER TABLE bookings ADD CONSTRAINT bookings_no_overlap
  EXCLUDE USING gist (
    space_id WITH =,
    int8range(starts_at, ends_at) WITH &&
  ) WHERE (status = 'active');
```

El `repository` traduce la violación (SQLSTATE `23P01`) al error de horario ocupado, que responde `409`. Ante un bloqueo mutuo (`40P01`) entre inserciones simultáneas, reintenta.

## 6. API (prefijo `/api`)

```text
GET    /health

POST   /auth/register
POST   /auth/login
GET    /me                                   sesión

GET    /coworkings
GET    /coworkings/{id}/branches
GET    /branches/{id}/spaces
GET    /branches/{id}/services
GET    /spaces/{id}
GET    /spaces/{id}/image
GET    /spaces/{id}/availability?date=YYYY-MM-DD

POST   /bookings                             sesión
GET    /bookings                             sesión
GET    /bookings/{id}                        sesión
DELETE /bookings/{id}                        sesión
PUT    /bookings/{id}/services               sesión
GET    /bookings/{id}/qr                     sesión
GET    /verifications/{code}

POST   /branches/{id}/spaces                 admin
PUT    /spaces/{id}                          admin
PUT    /spaces/{id}/image                    admin
DELETE /spaces/{id}                          admin
POST   /branches/{id}/services               admin
PUT    /services/{id}                        admin
DELETE /services/{id}                        admin
POST   /spaces/{id}/reactivate               admin
POST   /services/{id}/reactivate             admin
GET    /admin/branches/{id}/spaces           admin
GET    /admin/branches/{id}/services         admin
GET    /admin/bookings?page=1                admin
DELETE /admin/bookings/{id}                  admin
```

**Reservas**

- `POST /bookings` recibe `{"space_id", "date", "start_hour", "hours"}`, con fecha y hora de la sede.
- La reserva responde `id`, `space_id`, `starts_at`, `ends_at` (ISO 8601 con el desfase de la sede), `status`, `price_per_hour` y `total_price`.
- La disponibilidad devuelve todas las horas de atención: `[{"hour": 8, "available": true}]`.
- Toda reserva incluye además `branch_id`, `space_name`, `branch_name` y `coworking_name`. El detalle añade `verification_url`.
- `GET /bookings` devuelve todas las del usuario, las más recientes primero, sin paginar.
- `DELETE /bookings/{id}` responde `200` con la reserva cancelada. Repetirlo da `409 ALREADY_CANCELLED`.
- `services` es opcional al crear: `[{"service_id", "quantity"}]`, sin repetidos.
- `PUT /bookings/{id}/services` recibe `{"services": [...]}` con la lista completa; `[]` los quita todos.
- Toda reserva responde `services`: `[{"service_id", "name", "quantity", "unit_price"}]`.
- El QR se puede obtener aunque la reserva esté cancelada.
- La verificación responde `coworking_name`, `branch_name`, `space_name`, `starts_at`, `ends_at` y `status`.

Las rutas sin marca son públicas. Las respuestas usan JSON en `snake_case` y los listados son arreglos. El listado del admin muestra 20 reservas por página.

**Administración**

- Crear responde `201` y editar `200`, con el objeto. Desactivar responde `204`.
- `PUT` reemplaza el recurso. Espacio: `name`, `type`, `description`, `capacity`, `price_per_hour`. Servicio: `name`, `description`, `price`. Si falta alguno, `400`.
- Límites: nombre de 1 a 50 caracteres, descripción de 1 a 500, capacidad de 1 a 100, precio de 0 a 100000 centavos.
- Los listados de `/admin/branches/{id}` incluyen los desactivados y añaden `active`. Un espacio desactivado no incluye `image_url`.
- Reactivar responde `204`. Si no existe o ya está activo, `404`.
- Un miembro, o un admin de otro coworking, recibe `403`. Un recurso inexistente o desactivado, `404`.
- `GET /admin/bookings` responde `{"items", "page", "page_size": 20, "total"}`, por inicio descendente. Es el único listado que no es un arreglo. Cada reserva añade `member_name` y `member_email`.

**Formato de error**

```json
{ "code": "SLOT_TAKEN", "message": "This time slot is already booked." }
```

| HTTP | Cuándo | `code` |
|---|---|---|
| `400` | Datos inválidos, incluido un servicio de otra sede | `INVALID_INPUT`, `SERVICE_NOT_IN_BRANCH`, `OUTSIDE_OPENING_HOURS`, `BOOKING_IN_PAST`, `BOOKING_TOO_FAR`, `INVALID_IMAGE` |
| `401` | Sin sesión o credenciales incorrectas | `UNAUTHORIZED`, `INVALID_CREDENTIALS` |
| `403` | Sin permiso, reserva ajena o usuario bloqueado | `FORBIDDEN`, `USER_BLOCKED` |
| `404` | No existe el recurso, la ruta o el método | `NOT_FOUND` |
| `413` | Imagen demasiado grande | `IMAGE_TOO_LARGE` |
| `409` | Conflicto con el estado actual | `SLOT_TAKEN`, `CANCEL_TOO_LATE`, `ALREADY_CANCELLED`, `CHANGE_TOO_LATE`, `BOOKING_ENDED`, `EMAIL_TAKEN` |
| `500` | Error interno | `INTERNAL_ERROR` |
| `503` | La base de datos no responde (`/health`) | `DATABASE_UNAVAILABLE` |

**Archivos**

- QR: imagen PNG. Se pide con el token.
- `PUBLIC_WEB_URL` define la dirección del enlace; por defecto es `http://localhost:5173`. Para escanearlo desde un teléfono no puede ser `localhost`.
- Imágenes: JPEG o PNG de hasta 2 MB y 4096x4096, guardadas en `UPLOADS_DIR` (`uploads` por defecto; en Docker, un volumen) con nombre aleatorio.
- Se suben como `multipart/form-data`, campo `image`. El tipo se comprueba leyendo el archivo.
- Se vuelven a codificar para quitar metadatos como la ubicación; también se pierde la orientación guardada en ellos.
- `PUT` responde `200` con el espacio. Un espacio con foto incluye `image_url`, que cambia al reemplazarla. No hay ruta para quitarla.
- El seed borra las fotos.

## 7. Plan de iteraciones

Cada iteración entrega algo que se puede usar y probar.

### Iteración 0: la base funciona
- **Entrega:** la API arranca con SQLite en local y con PostgreSQL en Docker.
- **Incluye:** configuración, conexión, CORS y `GET /api/health`.
- **Lista cuando:** `GET /api/health` responde con ambos motores.

### Iteración 1: explorar espacios
- **Entrega:** consultar coworkings, sedes y espacios con su precio por hora.
- **Incluye:** migraciones, `cmd/seed` válido para ambos motores, zona horaria y horario por sede, paquetes `coworking` y `space`.
- **Lista cuando:** una prueba HTTP recorre de un coworking a sus espacios.

### Iteración 2: entrar a Nidos
- **Entrega:** registro e inicio de sesión.
- **Incluye:** JWT, roles, middleware en `auth`, usuarios de prueba (1 miembro, 1 bloqueado y 3 admins).
- **Lista cuando:** las pruebas HTTP cubren el inicio de sesión correcto, la contraseña incorrecta, el usuario bloqueado y un token anterior al bloqueo.

### Iteración 3: reservar
- **Entrega:** un miembro reserva un espacio por horas.
- **Incluye:** disponibilidad, reglas de duración, horario de la sede, pasado y cruces, restricción de exclusión, `total_price` guardado en la reserva.
- **Lista cuando:** hay pruebas de reserva exitosa, de horario ocupado (`409`) y de dos reservas simultáneas, en las que solo una entra.

### Iteración 4: gestionar mis reservas
- **Entrega:** ver y cancelar reservas, y obtener su QR.
- **Incluye:** límite de cancelación de un minuto, propiedad de las reservas, QR en PNG y verificación pública.
- **Lista cuando:** las pruebas cubren la cancelación, el PNG, la verificación de una reserva cancelada y el `403` de una reserva ajena.

### Iteración 5: servicios adicionales
- **Entrega:** añadir café, proyector, casillero o parqueadero.
- **Incluye:** servicios por sede, `quantity` (1 a 10) y `unit_price` en `booking_services`, y suma al total.
- **Lista cuando:** el total se actualiza y se rechazan servicios de otra sede.

### Iteración 6: administración
- **Entrega:** cada admin gestiona sus espacios, servicios y reservas.
- **Incluye:** permisos por coworking, desactivación y paginación.
- **Lista cuando:** un admin recibe `403` al modificar otro coworking.

### Iteración 7: imágenes
- **Entrega:** cada espacio puede tener una foto.
- **Incluye:** carga, validación de tipo y tamaño, y consulta de la imagen.
- **Lista cuando:** una prueba sube una imagen y la consulta, y se rechaza un archivo no válido.

## 8. Criterios para cerrar una iteración

Aplican a lo que cada iteración incluya.

- Pruebas del `service` con un repositorio falso.
- Pruebas del `repository` en SQLite y PostgreSQL.
- Al menos una prueba HTTP del flujo principal con `httptest`.
- La API arranca con `docker compose up --build`.
- README actualizado.

## 9. Cómo empezar el backend

Desde la carpeta `poc_coworking/backend`:

```bash
go mod init nidos
mkdir -p cmd/{api,seed} internal/{auth,coworking,space} internal/platform/{config,database,httpx}
```

**Iteración 0**

1. Crea `cmd/api/main.go` con `GET /api/health` y ejecútalo con `go run ./cmd/api`.
2. Agrega `config` y `database`.

**Iteración 1**

3. En `coworking` y `space`, escribe en este orden: `model.go`, `service.go`, un repositorio en memoria, `handler.go` y las pruebas.
4. Cuando pasen, agrega las migraciones, `repository.go` con SQL y `cmd/seed`.

**Iteración 2**

5. Repite el mismo orden en `auth` para el registro y el login.
