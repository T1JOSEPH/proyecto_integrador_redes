# ConectaPyme

Aplicación de **chat empresarial** para los trabajadores de una pyme, con arquitectura cliente-servidor en **Go**,
un servicio de autenticación en **FastAPI** y una red de dos sitios planificada con **OpenWrt**.
Proyecto Integrador de la Universidad Internacional del Ecuador (UIDE), que reúne tres materias:
**Programación Orientada a Objetos**, **Fundamentos de Seguridad** y **Tecnologías de Comunicación de Información de Red**.

**Integrantes:** José Vaca · Pedro Cañar · Dehivid Salgado

## Estado del proyecto

| Parte | Estado |
|---|---|
| Autenticación (FastAPI): login, Argon2id, sesiones, cuentas desactivadas | Implementada y probada |
| Servidor Go: validación de sesión, roles (RBAC), conversaciones con control de participantes | Implementado y probado (prototipo de la Fase 3 de Seguridad) |
| HTTPS/TLS (C-06), mensajes cifrados en reposo con AES-256-GCM y respaldos (C-08), bloqueo por intentos fallidos, límite de peticiones, modificar usuarios | Implementado y probado (PS-18 a PS-23). Certificado de prueba autofirmado; en producción se necesita una CA real y gestión de claves |
| Cliente Go (consola) y base de datos real en lugar del archivo cifrado | Pendiente (Programación, semanas 12 a 14) |
| Red: direccionamiento VLSM, DHCP, rutas estáticas, SSH | Hecho en simulación (Packet Tracer) |
| Red: VLAN, OSPF, NAT, firewall, OpenWrt | Pendiente |

> El código de `app-go/` y `auth-service/` es un prototipo funcional creado para demostrar los controles de seguridad.
> Debe revisarse e integrarse con el código de Programación del grupo.

## Estructura

```
app-go/            Servidor Go (cmd/server, internal/{auth,conversations,messages,server})
auth-service/      Servicio de autenticación FastAPI
network/           Configuraciones de red (sin credenciales) y archivos de Packet Tracer
tests/security/    Pruebas de seguridad automatizadas y sus evidencias
docs/              Informes por materia (programacion, seguridad, redes) y trazabilidad
research/          Análisis estadístico y sociotécnico (pendiente)
```

## Cómo ejecutarlo

Requisitos: Go 1.24+, Python 3.11+ y openssl (las pruebas generan un certificado TLS temporal).

```bash
# 1. Servicio de autenticación
cd auth-service
pip install -r requirements.txt
export AUTH_SERVICE_KEY="$(python -c 'import secrets;print(secrets.token_hex(24))')"   # use el mismo valor en el servidor Go
uvicorn main:app --port 9000

# 2. Servidor Go (otra terminal, con el mismo AUTH_SERVICE_KEY)
cd app-go
go run ./cmd/server
```

Las variables de entorno están descritas en `.env.example`. Los servicios no inician si falta `AUTH_SERVICE_KEY`.
Para crear la primera cuenta de administrador se llama a `POST /usuarios` del servicio FastAPI con la cabecera `X-Service-Key`.

## Pruebas

```bash
cd app-go && go test ./...           # pruebas unitarias (conversaciones y mensajes)
python tests/security/run_pruebas.py # 23 pruebas de seguridad contra el sistema real
```

La ejecución guarda la salida en `tests/security/evidencias/`. Resultado de la última ejecución: **23 de 23 aprobadas**.

## Documentación

- Programación: `docs/programacion/` (Fase 1: contexto y selección; Fase 2: requisitos y casos de uso; Fase 3: diseño)
- Seguridad: `docs/seguridad/` (Fase 2: diseño de seguridad; Fase 3: implementación y pruebas)
- Redes: `docs/redes/` (Fase 1: propuesta; Fase 2: prototipo en Packet Tracer; cronograma)
- Trazabilidad entre las tres materias: [`docs/trazabilidad.md`](docs/trazabilidad.md)

## Tareas y licencia

El avance por tareas está en [`TASKS.md`](TASKS.md). El código se publica bajo licencia MIT (ver [`LICENSE`](LICENSE)), según la propuesta de la Fase 1; el equipo y el docente deben confirmarla.

## Seguridad del repositorio

No se suben contraseñas, tokens, claves ni bases de datos (ver `.gitignore`). Las configuraciones de red usan `<redacted>`.
