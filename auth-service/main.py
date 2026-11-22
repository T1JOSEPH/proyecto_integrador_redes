"""Servicio de autenticación ConectaPyme (FastAPI).
Controles: C-01 validación de credenciales, C-03 Argon2id + salt, C-04 sesiones,
C-07 bloqueo de cuentas desactivadas. Los secretos salen de variables de entorno."""
import hashlib, os, secrets, sqlite3, time
from typing import Optional
from argon2 import PasswordHasher
from argon2.exceptions import VerifyMismatchError, InvalidHashError
from fastapi import FastAPI, Header, HTTPException
from pydantic import BaseModel

DB_PATH = os.environ.get("AUTH_DB", "auth.db")
SERVICE_KEY = os.environ.get("AUTH_SERVICE_KEY")          # secreto compartido con el servidor Go
SESSION_TTL = int(os.environ.get("SESSION_TTL_SECONDS", "1800"))
if not SERVICE_KEY:
    raise RuntimeError("Falta AUTH_SERVICE_KEY: el servicio no inicia sin secretos")

ph = PasswordHasher()  # Argon2id por defecto; genera un salt aleatorio único por contraseña
app = FastAPI(title="ConectaPyme Auth")

def db():
    c = sqlite3.connect(DB_PATH)
    c.row_factory = sqlite3.Row
    return c

def init():
    with db() as c:
        c.execute("""CREATE TABLE IF NOT EXISTS usuarios(
            usuario TEXT PRIMARY KEY, password_hash TEXT NOT NULL,
            rol TEXT NOT NULL CHECK(rol IN ('empleado','administrador')),
            activo INTEGER NOT NULL DEFAULT 1)""")
        c.execute("""CREATE TABLE IF NOT EXISTS sesiones(
            token_hash TEXT PRIMARY KEY, usuario TEXT NOT NULL, expira REAL NOT NULL)""")
init()

class Credenciales(BaseModel):
    usuario: str
    password: str

class NuevoUsuario(Credenciales):
    rol: str

def exigir_servicio(key: Optional[str]):
    if not key or not secrets.compare_digest(key, SERVICE_KEY):
        raise HTTPException(403, "Llamada no autorizada")

def th(token: str) -> str:
    return hashlib.sha256(token.encode()).hexdigest()  # el token nunca se guarda en claro

def password_valida(p: str) -> bool:
    return len(p) >= 8 and any(ch.isalpha() for ch in p) and any(ch.isdigit() for ch in p)

@app.post("/usuarios", status_code=201)
def crear(u: NuevoUsuario, x_service_key: Optional[str] = Header(None)):
    exigir_servicio(x_service_key)
    if not u.usuario.strip() or u.rol not in ("empleado", "administrador"):
        raise HTTPException(422, "Datos incompletos o rol inválido")
    if not password_valida(u.password):
        raise HTTPException(422, "La contraseña debe tener 8+ caracteres con letras y números")
    try:
        with db() as c:
            c.execute("INSERT INTO usuarios VALUES(?,?,?,1)",
                      (u.usuario, ph.hash(u.password), u.rol))
    except sqlite3.IntegrityError:
        raise HTTPException(409, "El usuario ya existe")
    return {"usuario": u.usuario, "rol": u.rol}

@app.get("/usuarios")
def listar(x_service_key: Optional[str] = Header(None)):
    exigir_servicio(x_service_key)
    with db() as c:  # nunca se devuelve password_hash
        return [dict(r) for r in c.execute("SELECT usuario, rol, activo FROM usuarios")]

@app.post("/usuarios/{usuario}/desactivar")
def desactivar(usuario: str, x_service_key: Optional[str] = Header(None)):
    exigir_servicio(x_service_key)
    with db() as c:
        n = c.execute("UPDATE usuarios SET activo=0 WHERE usuario=?", (usuario,)).rowcount
        c.execute("DELETE FROM sesiones WHERE usuario=?", (usuario,))
    if not n:
        raise HTTPException(404, "Usuario no existe")
    return {"usuario": usuario, "activo": False}

@app.post("/login")
def login(cred: Credenciales):
    with db() as c:
        r = c.execute("SELECT * FROM usuarios WHERE usuario=?", (cred.usuario,)).fetchone()
        try:
            if not r:
                ph.verify(ph.hash("relleno-tiempo-constante"), cred.password)  # evita enumerar usuarios por tiempo
                raise VerifyMismatchError()
            ph.verify(r["password_hash"], cred.password)
        except (VerifyMismatchError, InvalidHashError):
            raise HTTPException(401, "Credenciales no válidas")
        if not r["activo"]:
            raise HTTPException(403, "No fue posible iniciar sesión")
        token = secrets.token_urlsafe(32)
        c.execute("INSERT INTO sesiones VALUES(?,?,?)", (th(token), r["usuario"], time.time() + SESSION_TTL))
    return {"token": token, "rol": r["rol"], "expira_en": SESSION_TTL}

@app.get("/validate")
def validate(authorization: Optional[str] = Header(None)):
    if not authorization or not authorization.startswith("Bearer "):
        raise HTTPException(401, "Sesión requerida")
    h = th(authorization[7:])
    with db() as c:
        s = c.execute("SELECT * FROM sesiones WHERE token_hash=?", (h,)).fetchone()
        if not s or s["expira"] < time.time():
            if s: c.execute("DELETE FROM sesiones WHERE token_hash=?", (h,))
            raise HTTPException(401, "Sesión no válida o vencida")
        u = c.execute("SELECT usuario, rol, activo FROM usuarios WHERE usuario=?", (s["usuario"],)).fetchone()
        if not u or not u["activo"]:
            raise HTTPException(403, "Cuenta desactivada")
    return {"usuario": u["usuario"], "rol": u["rol"]}

@app.post("/logout")
def logout(authorization: Optional[str] = Header(None)):
    if authorization and authorization.startswith("Bearer "):
        with db() as c:
            c.execute("DELETE FROM sesiones WHERE token_hash=?", (th(authorization[7:]),))
    return {"ok": True}
