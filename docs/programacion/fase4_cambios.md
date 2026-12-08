# Cambios al programar respecto al diseño de la Fase 3

Diagrama actualizado (editable): [`diagrama_clases_fase4.mmd`](diagrama_clases_fase4.mmd).

| Cambio | Por qué |
|---|---|
| Se agregan los paquetes `internal/client`, `config` y `apperr`, y los comandos `cmd/client` y `cmd/gencert` | La Fase 4 pide que `cmd` arranque servidor y cliente; la configuración sale del código; los errores llevan un mensaje claro y su código HTTP |
| `ValidarSesion` devuelve `(Sesion, error)` en lugar de solo `error` | El servidor necesita el usuario y el rol para aplicar permisos (RF-SEC-02) |
| Se agregan `ServicioCuentas` y `Directorio` | FastAPI administra las credenciales (RNF-03); las interfaces permiten probar los gestores sin ese servicio |
| `Conversacion` agrega `Participa`; `Mensaje` agrega `ConversacionID` | Comprobar participantes (RF-SEC-05) y saber a qué conversación pertenece cada mensaje (CU-05) |
| Los atributos de `Usuario`, `Conversacion`, `Mensaje` y `Sesion` son públicos | `encoding/json` solo serializa campos exportados |
| `VerificarAcceso` queda en `Servidor` y `Ejecutar` en `Cliente` | `VerificarAcceso` figuraba en la sección 5.2 y no en el diagrama; `Ejecutar` contiene los menús de los prototipos |
| El almacenamiento es un archivo cifrado con AES-256-GCM (`Almacen` y `Cifrado`) | La Fase 3 dejó la tecnología por definir; cumple RNF-07 sin instalar un gestor de base de datos y protege los mensajes en reposo |
| Una conversación admite dos participantes | El alcance de la Fase 2 (CU-03) es conversar con otro trabajador |
