# ConectaPyme

Chat empresarial para los trabajadores de una pyme. Proyecto Integrador de la Universidad Internacional del Ecuador (UIDE):
Programación Orientada a Objetos, Fundamentos de Seguridad y Redes. **Grupo 4.**

## Interfaz gráfica

[Informe de interfaz y pruebas del grupo 4](docs/Interfaz_POO_Grupo4.pdf)

1. En el equipo servidor complete la sección **Equipo servidor** de este README. Deje FastAPI y el servidor Go en ejecución. Use cuentas ficticias en la red de pruebas.
2. En otro equipo instale Git, Go 1.24 o superior y un navegador moderno. Ejecute los comandos de **Equipo cliente**. Antes de arrancar, edite el archivo `.env` de la raíz y asigne a `SERVER_URL` la URL del servidor Go con su IP real y puerto. Para HTTPS siga la sección de TLS. No copie secretos del servidor al cliente.
3. Desde `app-go` compile, pruebe e inicie la interfaz.

```bash
go build ./...
go test ./...
go run ./cmd/gui
```

Abra [ConectaPyme local](http://127.0.0.1:8090) en ese equipo. Si el puerto está ocupado, defina `GUI_PORT` en el archivo `.env` y abra el puerto indicado. El navegador se conecta al proceso Go local. La barra lateral muestra la IP de salida hacia el servidor y el destino configurado. Use una IP numérica en `SERVER_URL` para las capturas.

Entre como `ana` o `luis` para conversar y como `admin` para gestionar cuentas. Use la contraseña definida al crear los usuarios. Pulse **Recibir mensajes** para actualizar el historial. Tab y Mayús+Tab recorren los controles, las flechas cambian la selección y Enter activa los botones. Pulse **Cerrar sesión** antes de cerrar la ventana. Recargar la página descarta el token local sin revocarlo en FastAPI. Para detener la interfaz use Ctrl+C.

La consola sigue disponible con `go run ./cmd/client`. La interfaz se sirve desde `cmd/gui` e `internal/gui` con HTML, CSS y JavaScript integrados en el binario. No requiere Node.js ni instalar librerías gráficas.


## Fase 4

Documento de la entrega: [`docs/Fase4_POO_Grupo4.pdf`](docs/Fase4_POO_Grupo4.pdf) ·
Cambios respecto al diseño: [`docs/programacion/fase4_cambios.md`](docs/programacion/fase4_cambios.md)

## Descripción y arquitectura

```
Cliente Go (web o consola)  --HTTP/HTTPS-->  Servidor Go  --HTTP/HTTPS-->  FastAPI (autenticación, SQLite)
                                           |
                                           v
                          Archivo cifrado (usuarios, conversaciones, mensajes)
```

- El **empleado** consulta usuarios, crea conversaciones, envía y recibe mensajes y revisa su historial.
- El **administrador** consulta, registra, modifica y desactiva usuarios.
- Cada operación privada valida la sesión en FastAPI. Si FastAPI no responde, el acceso se rechaza.
- La aplicación Go no guarda contraseñas: solo las reenvía a FastAPI, que guarda su hash Argon2id.

## Requisitos

- Git, Go 1.24 o superior y Python 3.10 o superior (el cliente solo necesita Git y Go).
- Dos equipos en la misma red para ejecutar servidor y cliente por separado.

## Instalación y ejecución

En Windows (PowerShell) use `copy` en lugar de `cp` y `python` en lugar de `python3`.

### Equipo servidor

```bash
git clone https://github.com/T1JOSEPH/proyecto_integrador_redes
cd proyecto_integrador_redes
cp .env.example .env
python3 -c "import secrets;print(secrets.token_hex(24))"   # pegar en AUTH_SERVICE_KEY
python3 -c "import secrets;print(secrets.token_hex(32))"   # pegar en MESSAGES_KEY
```

Terminal 1, autenticación:

```bash
cd auth-service
python3 -m pip install -r requirements.txt
python3 crear_usuarios_prueba.py        # solo la primera vez; pide la contraseña de prueba
python3 -m uvicorn main:app --port 9000 --env-file ../.env
```

Terminal 2, servidor:

```bash
cd app-go
go run ./cmd/server
```

Anote la IP del equipo (`ipconfig` en Windows, `ip a` en Linux) y permita el puerto 8080 en el firewall.

### Equipo cliente

```bash
git clone https://github.com/T1JOSEPH/proyecto_integrador_redes
cd proyecto_integrador_redes
cp .env.example .env     # solo hace falta SERVER_URL=http://IP_DEL_SERVIDOR:8080
cd app-go
go run ./cmd/gui
```

### Con HTTPS/TLS (RNF-06)

1. En el servidor: `cd app-go` y `go run ./cmd/gencert IP_DEL_SERVIDOR 127.0.0.1`.
2. En su `.env`: `TLS_CERT=cert.pem`, `TLS_KEY=key.pem`, `AUTH_CA_FILE=cert.pem`, `AUTH_URL=https://127.0.0.1:9000`.
3. Arrancar FastAPI agregando `--ssl-keyfile ../app-go/key.pem --ssl-certfile ../app-go/cert.pem`.
4. Copiar solo `cert.pem` a la carpeta `app-go` del cliente y definir `SERVER_URL=https://IP_DEL_SERVIDOR:8080` y `SERVER_CA_FILE=cert.pem`.

El certificado es autofirmado y sirve para pruebas; en producción se usa uno emitido por una autoridad certificadora.

## Variables de entorno

Se leen del entorno o del archivo `.env` de la raíz (las del entorno tienen prioridad).

| Variable | Usa | Para qué |
|---|---|---|
| `AUTH_SERVICE_KEY` | Servidor, FastAPI | Secreto compartido (obligatoria) |
| `MESSAGES_KEY` | Servidor | Clave AES-256 en hexadecimal (obligatoria). Si se pierde, no se recuperan los datos |
| `AUTH_URL` | Servidor | Dirección de FastAPI (obligatoria) |
| `LISTEN_ADDR` | Servidor | Dirección y puerto donde escucha (obligatoria) |
| `SERVER_URL` | Cliente | Dirección del servidor (obligatoria) |
| `DATA_FILE`, `BACKUP_DIR` | Servidor | Archivo de datos y carpeta de respaldos |
| `RATE_LIMIT_PER_MIN` | Servidor | Solicitudes por IP y minuto (0 = sin límite) |
| `TLS_CERT`, `TLS_KEY`, `AUTH_CA_FILE`, `SERVER_CA_FILE` | Servidor, cliente | HTTPS/TLS |
| `AUTH_DB`, `SESSION_TTL_SECONDS`, `MAX_FAILED`, `LOCKOUT_SECONDS` | FastAPI | Base de datos, duración de la sesión y bloqueo por intentos |

## Usuarios de prueba ficticios

| Usuario | Rol |
|---|---|
| `admin` | administrador |
| `ana` | empleado |
| `luis` | empleado |

Los crea `auth-service/crear_usuarios_prueba.py` con la contraseña que usted escriba (8 o más caracteres, con letras y números).

## Estructura de carpetas

```
app-go/cmd/          server, client y gencert (certificado de prueba)
app-go/internal/     auth, users, conversations, messages, storage, server, client, config, apperr
auth-service/        Servicio de autenticación FastAPI
tests/fase4/         Pruebas del plan de la Fase 3 y medición de disponibilidad
tests/security/      Pruebas de seguridad
docs/                Documentos por materia
network/             Configuraciones de red
```

## Cómo ejecutar las pruebas

```bash
cd app-go && go test ./...                      # pruebas unitarias y de los cinco casos de autenticación
cd .. && python3 -m pip install -r auth-service/requirements.txt
python3 tests/fase4/pruebas_cp.py               # CP-02 a CP-17 y CP-19 a CP-28
python3 tests/security/run_pruebas.py           # pruebas de seguridad (requiere openssl)
```

- **CP-01:** servidor y cliente en dos equipos, siguiendo la sección de instalación.
- **CP-18:** dejar `python3 tests/fase4/disponibilidad.py http://IP_DEL_SERVIDOR:8080` funcionando 7 días.

## Licencia

MIT (ver [`LICENSE`](LICENSE)).

## Créditos

- **Go:** biblioteca estándar, incluidos embed, net/http e io/fs para la interfaz. HTML, CSS y JavaScript nativos.
- **Python:** FastAPI, Uvicorn, Pydantic, argon2-cffi, python-dotenv y HTTPX (pruebas), cada una con su licencia.
- **Uso de IA:** el proyecto se desarrolló en conjunto con Claude (Anthropic) como asistente. Claude generó código del servidor, el cliente, el servicio de autenticación, las pruebas, este README y la lista de cambios. ChatGPT apoyó documentos anteriores y Codex asistió en la interfaz, las pruebas y el informe.

## Autores

José Vaca, Pedro Cañar y Dehivid Salgado.

**Aporte de cada uno:**

- José Vaca: componente de Programación Orientada a Objetos.
- Pedro Cañar: componente de Redes.
- Dehivid Salgado: pruebas del servicio FastAPI, ejecución en dos equipos y entrega; además, Probabilidad y Estadística y Tecnología y Sociedad.
