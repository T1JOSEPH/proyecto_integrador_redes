"""Ejecuta las pruebas de seguridad de la Fase 3 contra el sistema real
(FastAPI :9000 + servidor Go :8080) y guarda la evidencia en tests/security/evidencias/.
Uso: python tests/security/run_pruebas.py   (requiere Go, y pip install -r auth-service/requirements.txt)"""
import json, os, secrets, sqlite3, subprocess, sys, tempfile, time, httpx

BASE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.dirname(os.path.dirname(BASE))  # raíz del repositorio
EV = os.path.join(BASE, "evidencias")
os.makedirs(EV, exist_ok=True)
DB = os.path.join(EV, "auth_prueba.db")
for f in (DB,): 
    if os.path.exists(f): os.remove(f)

KEY = secrets.token_hex(16)                                  # secreto de prueba aleatorio, nunca se imprime
P = {n: "Pw" + secrets.token_hex(5) + "9" for n in ("admin", "ana", "luis", "inactivo")}  # contraseñas de prueba aleatorias
env = dict(os.environ, AUTH_DB=DB, AUTH_SERVICE_KEY=KEY, AUTH_URL="http://127.0.0.1:9000")

fa = subprocess.Popen([sys.executable, "-m", "uvicorn", "main:app", "--port", "9000", "--log-level", "warning"],
                      cwd=os.path.join(ROOT, "auth-service"), env=env)
golog = open(os.path.join(EV, "log_servidor_go.txt"), "w")
BIN = os.path.join(tempfile.mkdtemp(), "conectapyme-server")
subprocess.run(["go", "build", "-o", BIN, "./cmd/server"], cwd=os.path.join(ROOT, "app-go"), check=True)
go = subprocess.Popen([BIN], env=env, stderr=golog, stdout=golog)
time.sleep(3)

S = "http://127.0.0.1:8080"
SVC = {"X-Service-Key": KEY}
out, results = [], []
def mask(s):
    s = str(s)
    for n, p in P.items(): s = s.replace(p, f"<pwd-{n}>")
    return s
def log(line=""): out.append(mask(line)); print(mask(line))

def show(r):
    try: body = r.json()
    except Exception: body = r.text
    if isinstance(body, dict) and "token" in body: body = {**body, "token": "<token-redactado>"}
    return f"HTTP {r.status_code} -> {json.dumps(body, ensure_ascii=False)}"

def test(pid, req, accion, esperado, fn):
    log(f"[{pid}] {accion}")
    log(f"    Requisito/Control: {req}")
    log(f"    Resultado esperado: {esperado}")
    ok, detalle = fn()
    log(f"    Resultado obtenido: {detalle}")
    log(f"    Estado: {'APROBADA' if ok else 'FALLIDA'}\n")
    results.append({"id": pid, "req": req, "accion": accion, "esperado": esperado, "obtenido": mask(detalle), "estado": "Aprobada" if ok else "Fallida"})

# --- preparación: cuentas semilla creadas con la clave de servicio (no con la API pública)
for u, rol in (("admin", "administrador"), ("ana", "empleado"), ("luis", "empleado"), ("inactivo", "empleado")):
    r = httpx.post("http://127.0.0.1:9000/usuarios", headers=SVC, json={"usuario": u, "password": P[u], "rol": rol})
    assert r.status_code == 201, r.text
def login(u, p=None): return httpx.post(f"{S}/login", json={"usuario": u, "password": p or P[u]})
tok = {u: login(u).json()["token"] for u in ("admin", "ana", "luis")}
H = lambda u: {"Authorization": f"Bearer {tok[u]}"}

log("=" * 70); log("EJECUCIÓN DE PRUEBAS DE SEGURIDAD - ConectaPyme - " + time.strftime("%Y-%m-%d %H:%M:%S")); log("=" * 70 + "\n")

def ps01():
    r = login("ana"); return r.status_code == 200 and "token" in r.json(), show(r)
test("PS-01", "RF-SEC-01 / C-01", "Iniciar sesión con usuario y contraseña correctos", "HTTP 200 y se emite una sesión", ps01)

def ps02():
    r = login("ana", "ClaveIncorrecta1"); return r.status_code == 401, show(r)
test("PS-02", "RF-SEC-01 / C-01", "Iniciar sesión con contraseña incorrecta", "HTTP 401, sin sesión", ps02)

def ps03():
    r = httpx.post(f"{S}/usuarios", headers=H("ana"), json={"usuario": "intruso", "password": "Abcdef12", "rol": "empleado"})
    return r.status_code == 403, show(r)
test("PS-03", "RF-SEC-02 / C-02", "Empleado intenta registrar un usuario nuevo", "HTTP 403, operación denegada", ps03)

def ps04():
    r = httpx.post(f"{S}/usuarios", headers=H("admin"), json={"usuario": "nuevo", "password": "Abcdef12", "rol": "empleado"})
    return r.status_code == 201, show(r)
test("PS-04", "RF-SEC-02 / C-02", "Administrador registra un usuario nuevo", "HTTP 201, operación permitida", ps04)

def ps05():
    c = sqlite3.connect(DB); filas = c.execute("SELECT usuario, password_hash FROM usuarios").fetchall(); c.close()
    todos_hash = all(h.startswith("$argon2id$") for _, h in filas)
    sin_claro = all(p not in h for _, h in filas for p in P.values())
    distintos = len({h for _, h in filas}) == len(filas)
    lineas = "; ".join(f"{u}: {h[:38]}..." for u, h in filas)
    resp = httpx.get(f"{S}/usuarios", headers=H("ana")).text
    sin_fuga = "argon2" not in resp and "password" not in resp
    return todos_hash and sin_claro and distintos and sin_fuga, (
        f"BD (SELECT usuario, password_hash): {lineas}. Todos Argon2id={todos_hash}; "
        f"ninguna contraseña en claro={sin_claro}; hashes distintos (salt único)={distintos}; "
        f"GET /usuarios no expone hashes={sin_fuga}")
test("PS-05", "RF-SEC-03 / C-03", "Revisar cómo se almacenan las contraseñas en la base de datos", "Solo valores Argon2id, nunca texto plano", ps05)

def ps06():
    r = httpx.get(f"{S}/conversaciones/1/mensajes"); r2 = httpx.get(f"{S}/usuarios", headers={"Authorization": "Bearer token-falso"})
    return r.status_code == 401 and r2.status_code == 401, f"sin token: {show(r)} | token falso: {show(r2)}"
test("PS-06", "RF-SEC-04 / C-04", "Acceder a una función privada sin sesión o con token falso", "HTTP 401 en ambos casos", ps06)

def ps07():
    c = httpx.post(f"{S}/conversaciones", headers=H("ana"), json={"con": "nuevo"}).json()
    httpx.post(f"{S}/conversaciones/{c['id']}/mensajes", headers=H("ana"), json={"contenido": "Mensaje privado de prueba"})
    propia = httpx.get(f"{S}/conversaciones/{c['id']}/mensajes", headers=H("ana"))
    ajena = httpx.get(f"{S}/conversaciones/{c['id']}/mensajes", headers=H("luis"))
    return propia.status_code == 200 and ajena.status_code == 403, f"participante (ana): HTTP {propia.status_code}; no participante (luis): {show(ajena)}"
test("PS-07", "RF-SEC-05 / C-05", "Consultar una conversación de la que el usuario no es participante", "Participante HTTP 200; ajeno HTTP 403", ps07)

def ps08():
    a = login("inactivo")  # primero válido
    d = httpx.post(f"{S}/usuarios/inactivo/desactivar", headers=H("admin"))
    r = login("inactivo")
    vieja = httpx.get(f"{S}/usuarios", headers={"Authorization": f"Bearer {a.json()['token']}"})
    return d.status_code == 200 and r.status_code == 403 and vieja.status_code in (401, 403), (
        f"antes de desactivar login={a.status_code}; desactivar: {show(d)}; login posterior: {show(r)}; sesión previa: HTTP {vieja.status_code}")
test("PS-08", "RF-SEC-07 / C-07", "Iniciar sesión con una cuenta desactivada (y reutilizar su sesión anterior)", "Ingreso rechazado (403) y sesión previa invalidada", ps08)

# --- pruebas adicionales
def ps09():
    r = httpx.post(f"{S}/usuarios", headers=H("admin"), json={"usuario": "debil", "password": "12345", "rol": "empleado"})
    return r.status_code == 422, show(r)
test("PS-09", "Política de contraseñas (complementa RF-SEC-01)", "Registrar usuario con contraseña débil (12345)", "HTTP 422, registro rechazado", ps09)

def ps10():
    r = httpx.post(f"{S}/conversaciones", headers=H("admin"), json={"con": "ana"})
    return r.status_code == 403, show(r)
test("PS-10", "RF-SEC-02 / C-02 (matriz 4.4)", "Administrador intenta crear una conversación (restringido en la matriz)", "HTTP 403", ps10)

def ps11():
    c = sqlite3.connect(DB); c.execute("UPDATE sesiones SET expira = 1"); c.commit(); c.close()
    r = httpx.get(f"{S}/usuarios", headers=H("luis"))
    return r.status_code == 401, "se forzó el vencimiento de la sesión en la BD de prueba; " + show(r)
test("PS-11", "RF-SEC-04 / C-04", "Usar una sesión vencida", "HTTP 401, solicitar nuevo ingreso", ps11)

def ps12():
    t = login("ana").json()["token"]; hd = {"Authorization": f"Bearer {t}"}
    tl = login("luis").json()["token"]; hl = {"Authorization": f"Bearer {tl}"}
    us = httpx.get(f"{S}/usuarios", headers=hd)
    c = httpx.post(f"{S}/conversaciones", headers=hd, json={"con": "luis"})
    cid = c.json()["id"]
    env_ = httpx.post(f"{S}/conversaciones/{cid}/mensajes", headers=hd, json={"contenido": "Hola Luis, mensaje de prueba"})
    rec = httpx.get(f"{S}/conversaciones/{cid}/mensajes", headers=hl)
    ok = us.status_code == 200 and c.status_code == 201 and env_.status_code == 201 and rec.status_code == 200 and rec.json()[0]["contenido"].startswith("Hola Luis")
    return ok, (f"consultar usuarios: HTTP {us.status_code} ({len(us.json())} cuentas); crear conversación: HTTP {c.status_code}; enviar mensaje: HTTP {env_.status_code}; "
                f"el destinatario (luis) lee la conversación: HTTP {rec.status_code} con {len(rec.json())} mensaje(s)")
test("PS-12", "RF-SEC-01, RF-SEC-04, RF-SEC-05 / C-01, C-04, C-05 (flujo permitido)", "Empleado con sesión válida consulta usuarios, crea una conversación y envía un mensaje que su destinatario recibe", "Todas las operaciones permitidas (200/201) y el mensaje llega al destinatario", ps12)

def ps13():
    t = login("ana").json()["token"]; hd = {"Authorization": f"Bearer {t}"}
    antes = httpx.get(f"{S}/usuarios", headers=hd)
    out = httpx.post(f"{S}/logout", headers=hd)
    despues = httpx.get(f"{S}/usuarios", headers=hd)
    return antes.status_code == 200 and out.status_code == 200 and despues.status_code == 401, f"con sesión: HTTP {antes.status_code}; cerrar sesión: HTTP {out.status_code}; reutilizar el mismo token: {show(despues)}"
test("PS-13", "RF-SEC-04 / C-04 (CU-10)", "Cerrar sesión y volver a usar el mismo token", "Antes 200; después del cierre HTTP 401", ps13)

def ps14():
    r = login("admin' OR '1'='1", "x' OR '1'='1")
    r2 = login("ana")  # login nuevo: las sesiones anteriores se vencieron en PS-11
    sin_error = "Traceback" not in r.text and "sqlite" not in r.text.lower() and "syntax" not in r.text.lower()
    return r.status_code == 401 and sin_error and r2.status_code == 200, f"usuario y clave con \"' OR '1'='1\": {show(r)}; sin errores internos visibles={sin_error}; un login legítimo posterior funciona (HTTP {r2.status_code})"
test("PS-14", "Validación de entradas / consultas parametrizadas (complementa RF-SEC-01)", "Intentar inyección SQL (' OR '1'='1) en el inicio de sesión", "HTTP 401, sin errores internos y sin acceso", ps14)

def ps15():
    r = httpx.post(f"{S}/login", content=b'{"usuario":"ana","password":"' + b"A" * 20000 + b'"}', headers={"Content-Type": "application/json"})
    return r.status_code in (400, 413, 422), f"cuerpo de 20 KB (límite 4 KB): {show(r)[:140]}"
test("PS-15", "Límite de tamaño de solicitud (medida complementaria)", "Enviar una solicitud de login de 20 KB", "La solicitud se rechaza (HTTP 4xx)", ps15)

def ps16():
    fa.terminate(); fa.wait(); time.sleep(1)
    r = login("ana")
    return r.status_code == 503, show(r)
test("PS-16", "Disponibilidad de FastAPI (Prog. Fase 3, CP-28)", "Iniciar sesión con el servicio FastAPI detenido", "HTTP 503, no se permite el ingreso (falla cerrada)", ps16)

def ps17():
    limpio = {k: v for k, v in env.items() if k != "AUTH_SERVICE_KEY"}
    a = subprocess.run([sys.executable, "-c", "import main"], cwd=os.path.join(ROOT, "auth-service"), env=limpio, capture_output=True, text=True)
    g = subprocess.run([BIN], env=limpio, capture_output=True, text=True, timeout=10)
    ok = a.returncode != 0 and "AUTH_SERVICE_KEY" in a.stderr and g.returncode != 0 and "AUTH_SERVICE_KEY" in g.stderr
    return ok, f"FastAPI sin secreto: código de salida {a.returncode} (\"{a.stderr.strip().splitlines()[-1]}\"); servidor Go sin secreto: código de salida {g.returncode} (\"{g.stderr.strip().splitlines()[-1][20:]}\")"
test("PS-17", "Protección de secretos de configuración (complementa C-03)", "Iniciar FastAPI y el servidor Go sin la variable AUTH_SERVICE_KEY", "Ninguno de los dos inicia", ps17)

go.terminate(); go.wait(); golog.close()
log("RESUMEN: " + ", ".join(f"{r['id']}={r['estado']}" for r in results))
open(os.path.join(EV, "salida_pruebas.txt"), "w").write("\n".join(out))
os.path.exists(DB) and os.remove(DB)  # la BD de prueba no se conserva
json.dump(results, open(os.path.join(EV, "resultados.json"), "w"), ensure_ascii=False, indent=1)
