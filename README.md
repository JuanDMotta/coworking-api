# Nidos backend

API para reservar espacios y servicios en coworkings. La arquitectura y el plan están en
[`nidos-arquitectura.md`](nidos-arquitectura.md).

## Requisitos

- Go 1.27
- Docker con Docker Compose

## Ejecutar en local (SQLite)

```bash
cp .env.example .env   # define JWT_SECRET y SEED_PASSWORD
go run ./cmd/api
curl http://localhost:8080/api/health
```

## Ejecutar con Docker (PostgreSQL)

Define `JWT_SECRET` y `POSTGRES_PASSWORD` en `.env` y ejecuta:

```bash
docker compose up --build
```

PostgreSQL queda disponible en `localhost:5433`.

## Datos de prueba

`cmd/seed` **borra los datos** y carga 3 coworkings, 6 sedes, 18 espacios,
24 servicios y 5 usuarios, todos con la contraseña de `SEED_PASSWORD`:

| Correo | Rol |
|---|---|
| `member@nidos.test` | miembro |
| `blocked@nidos.test` | miembro bloqueado |
| `admin.manuela@nidos.test` | admin |
| `admin.mergamino@nidos.test` | admin |
| `admin.takuba@nidos.test` | admin |

```bash
go run ./cmd/seed                        # SQLite local
docker compose run --rm --build seed     # PostgreSQL de Docker
```

## Reservar

```bash
curl -X POST http://localhost:8080/api/bookings \
  -H "Authorization: Bearer <token>" \
  -d '{"space_id":1,"date":"YYYY-MM-DD","start_hour":10,"hours":2,"services":[{"service_id":1,"quantity":2}]}'
```

`services` es opcional. Para cambiarlos después se envía la lista completa; `[]` los quita todos:

```bash
curl -X PUT http://localhost:8080/api/bookings/1/services \
  -H "Authorization: Bearer <token>" \
  -d '{"services":[{"service_id":1,"quantity":3}]}'
```

La fecha y la hora son las de la sede.

## Fotos

```bash
curl -X PUT http://localhost:8080/api/spaces/1/image \
  -H "Authorization: Bearer <token de admin>" \
  -F image=@photo.jpg
```

JPEG o PNG de hasta 2 MB y 4096x4096. Se vuelven a codificar para quitar metadatos, por lo que
una foto que dependa de ellos para su orientación puede verse girada. El seed borra las fotos.

## Pruebas

```bash
go test ./...
```

Las pruebas de `repository` usan SQLite. Para probar también PostgreSQL:

```bash
docker compose up -d db
docker compose exec db createdb -U nidos nidos_test   # solo la primera vez
TEST_DATABASE_URL="postgres://nidos:CLAVE@localhost:5433/nidos_test?sslmode=disable" go test ./...
```

## API disponible

```text
GET  /api/health
POST /api/auth/register
POST /api/auth/login
GET  /api/me                        (requiere Authorization: Bearer <token>)
GET  /api/coworkings
GET  /api/coworkings/{id}/branches
GET  /api/branches/{id}/spaces
GET  /api/branches/{id}/services
GET  /api/spaces/{id}
GET  /api/spaces/{id}/image
GET  /api/spaces/{id}/availability?date=YYYY-MM-DD
POST /api/bookings                  (miembros, con token)
GET    /api/bookings                (con token)
GET    /api/bookings/{id}           (con token, solo el dueño)
DELETE /api/bookings/{id}           (con token, solo el dueño)
GET    /api/bookings/{id}/qr        (con token, solo el dueño; imagen PNG)
GET    /api/verifications/{code}
PUT    /api/bookings/{id}/services  (con token, solo el dueño)

Solo admins, sobre su propio coworking:

POST   /api/branches/{id}/spaces
PUT    /api/spaces/{id}
PUT    /api/spaces/{id}/image      (formulario con el campo image)
DELETE /api/spaces/{id}
POST   /api/branches/{id}/services
PUT    /api/services/{id}
DELETE /api/services/{id}
POST   /api/spaces/{id}/reactivate
POST   /api/services/{id}/reactivate
GET    /api/admin/branches/{id}/spaces    (incluye los desactivados)
GET    /api/admin/branches/{id}/services  (incluye los desactivados)
GET    /api/admin/bookings?page=1
DELETE /api/admin/bookings/{id}
```

## Configuración

| Variable | Valor por defecto | Uso |
|---|---|---|
| `HTTP_PORT` | `8080` | Puerto de la API |
| `DB_DRIVER` | `sqlite` | `sqlite` o `postgres` |
| `SQLITE_PATH` | `nidos.db` | Archivo de SQLite |
| `DATABASE_URL` | | URL de PostgreSQL, obligatoria con `postgres` |
| `CORS_ALLOWED_ORIGIN` | `http://localhost:5173` | Origen de la web |
| `PUBLIC_WEB_URL` | `http://localhost:5173` | Dirección de la web en el enlace del QR |
| `UPLOADS_DIR` | `uploads` | Carpeta de las fotos |
| `JWT_SECRET` | | Secreto de los tokens, obligatorio para la API |
| `SEED_PASSWORD` | | Contraseña de los usuarios de prueba |
| `POSTGRES_PASSWORD` | | Contraseña de PostgreSQL en Docker Compose |
