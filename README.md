# Wallet API

API RESTful de finanzas personales con MySQL persistente y autenticación JWT.

## Estructura del proyecto

- `cmd/api/`: punto de entrada actual de la API.
- `internal/core/`: dominio, puertos e implementación de servicios.
- `internal/adapters/handlers/http/`: handlers HTTP.
- `internal/adapters/repositories/mysql/`: adaptadores de persistencia MySQL.
- `middlewares/`: middleware de autenticación JWT.
- `database/init.sql`: script de creación de base de datos y datos iniciales.
- `.env.example`: ejemplo de configuración de variables de entorno.

## Endpoints

- `POST /api/auth/register`
- `POST /api/auth/login`
- `GET /api/transactions`
- `POST /api/transactions`
- `PUT /api/transactions/{id}`
- `DELETE /api/transactions/{id}`

## Variables de entorno

Puede usar `MYSQL_DSN` o los valores individuales:

- `MYSQL_DSN`
- `MYSQL_USER`
- `MYSQL_PASSWORD`
- `MYSQL_HOST`
- `MYSQL_PORT`
- `MYSQL_DATABASE`
- `JWT_SECRET`
- `PORT`

> En producción, siempre configure `JWT_SECRET` con un valor fuerte y único.

## Iniciar localmente

1. Ejecutar `go mod tidy`
2. Copiar `.env.example` a `.env`
3. Actualizar las variables dentro de `.env`
4. Crear la base de datos en MySQL:
   ```sh
   mysql -u root -p < database/init.sql
   ```
5. Ejecutar la API:
   ```sh
   go run ./cmd/api
   ```

## Despliegue en AWS EC2

1. Instalar Go y MySQL / usar RDS.
2. Copiar el archivo `.env` o definir variables de entorno en el servicio.
3. Crear la base de datos con `database/init.sql`.
4. Construir el ejecutable:
   ```sh
   go build -o wallet-api ./cmd/api
   ```
5. Ejecutar el binario en segundo plano o usar systemd:
   ```sh
   ./wallet-api
   ```
6. Asegurar que el Security Group permita acceso al puerto configurado (`8080` por defecto).

## Notas de seguridad y operación

- Use un usuario de MySQL dedicado en lugar de `root` para producción.
- Configure `JWT_SECRET` en el entorno de EC2, no en el repositorio.
- Compruebe `MYSQL_HOST` y `MYSQL_PORT` si conecta a RDS o a un servidor separado.
- Si usa EC2, puede ejecutar el servicio con `nohup ./wallet-api &` o con un servicio de `systemd`.
