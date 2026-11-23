# Trazabilidad entre materias

Relaciona los requisitos de Seguridad (RF-SEC) con los de Programación (RF-SW, RNF, CU, CP), el código y las pruebas de seguridad (PS).

| Requisito de seguridad | Requisito / caso de uso (Programación) | Prueba (Programación) | Control y código | Prueba de seguridad | Estado |
|---|---|---|---|---|---|
| RF-SEC-01 Autenticación | RF-SW-02.1, CU-01 | CP-02, CP-03, CP-22 | C-01 · `auth-service/main.py` (`/login`) | PS-01, PS-02, PS-09, PS-12, PS-14, PS-19 | Aprobada |
| RF-SEC-02 Permisos por rol | RF-SW-02.7 a 02.9, CU-07 a CU-09 | CP-09, CP-11 | C-02 · `app-go/internal/auth` (`Requerir`) | PS-03, PS-04, PS-10, PS-21, PS-23 | Aprobada |
| RF-SEC-03 Hash con salt | RNF-03 | CP-17, CP-26 | C-03 · Argon2id en `auth-service/main.py` | PS-05 | Aprobada |
| RF-SEC-04 Sesión válida | RF-SW-02.10, RF-SW-03, CU-10 | CP-13, CP-25, CP-28 | C-04 · `/validate` y `internal/auth` | PS-06, PS-11, PS-13, PS-16 | Aprobada |
| RF-SEC-05 Solo participantes | RF-SW-02.5, 02.6, CU-05, CU-06 | CP-07, CP-08 | C-05 · `app-go/internal/conversations` | PS-07, PS-12 | Aprobada |
| RF-SEC-06 HTTPS/TLS | RNF-06 | CP-20 | C-06 · TLS 1.2+ en `app-go/cmd/server` y FastAPI (uvicorn); `auth.NewClienteTLS` | PS-18 | Aprobada |
| RF-SEC-07 Cuentas desactivadas | RF-SW-02.9, CU-09 | CP-11, CP-27 | C-07 · `auth-service/main.py` | PS-08 | Aprobada |
| (RF-SEC-03) Respaldos cifrados | RNF-07 | CP-21 | C-08 · `app-go/internal/storage` (AES-256-GCM) y `POST /respaldos` | PS-20, PS-21 | Aprobada |

Informes: `docs/programacion/`, `docs/seguridad/`. Evidencias de ejecución: `tests/security/evidencias/`.

Pruebas complementarias: PS-12 (flujo permitido completo), PS-13 (cierre de sesión), PS-14 (inyección SQL), PS-15 (límite de tamaño), PS-16 (FastAPI caído, falla cerrada), PS-17 (sin secretos no inicia), PS-19 (bloqueo tras 5 intentos fallidos), PS-22 (límite de peticiones por IP), PS-23 (modificar usuario e invalidar sesiones).
