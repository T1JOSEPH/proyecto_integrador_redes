"""Ejecuta las pruebas de seguridad de la Fase 3 contra el sistema real
(FastAPI :9000 + servidor Go :8080) y guarda la evidencia en tests/security/evidencias/.
Uso: python tests/security/run_pruebas.py   (requiere Go, y pip install -r auth-service/requirements.txt)"""
import json, os, secrets, shutil, sqlite3, subprocess, sys, tempfile, time, httpx

BASE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.dirname(os.path.dirname(BASE))  # raíz del repositorio
EV = os.path.join(BASE, "evidencias")
os.makedirs(EV, exist_ok=True)
DB = os.path.join(EV, "auth_prueba.db")
for f in (DB,): 
    if os.path.exists(f): os.remove(f)

KEY = secrets.token_hex(16)                                  # secreto de prueba aleatorio, nunca se imprime
MKEY = secrets.token_hex(32)                                 # clave AES-256 de prueba (64 hex), nunca se imprime
P = {n: "Pw" + secrets.token_hex(5) + "9" for n in ("admin", "ana", "luis", "inactivo", "bloq", "temporal")}  # contraseñas de prueba aleatorias

# C-06: certificado autofirmado SOLO para pruebas, generado en una carpeta temporal (nunca se guarda en el repositorio)
TMP = tempfile.mkdtemp()
CERT, PKEY = os.path.join(TMP, "cert.pem"), os.path.join(TMP, "key.pem")
subprocess.run(["openssl", "req", "-x509", "-newkey", "rsa:2048", "-nodes", "-keyout", PKEY, "-out", CERT, "-days", "2",
                "-subj", "/CN=localhost", "-addext", "subjectAltName=IP:127.0.0.1,DNS:localhost"], check=True, capture_output=True)
os.environ["SSL_CERT_FILE"] = CERT                           # los clientes de prueba confían solo en este certificado
DATA, BKP = os.path.join(TMP, "datos", "conversaciones.enc"), os.path.join(TMP, "respaldos")

env = dict(os.environ, ENV_FILE=os.devnull, AUTH_DB=DB, AUTH_SERVICE_KEY=KEY, AUTH_URL="https://127.0.0.1:9000", AUTH_CA_FILE=CERT,
           TLS_CERT=CERT, TLS_KEY=PKEY, MESSAGES_KEY=MKEY, DATA_FILE=DATA, BACKUP_DIR=BKP, RATE_LIMIT_PER_MIN="1000")

def esperar(url, intentos=80):
    import socket
    puerto = int(url.rsplit(":", 1)[1].split("/")[0])  # solo comprueba que el puerto acepte conexiones (no consume el límite de peticiones)
    for _ in range(intentos):
        try: socket.create_connection(("127.0.0.1", puerto), timeout=1).close(); return True
        except OSError: time.sleep(0.25)
    return False

fa = subprocess.Popen([sys.executable, "-m", "uvicorn", "main:app", "--port", "9000", "--log-level", "warning",
                       "--ssl-keyfile", PKEY, "--ssl-certfile", CERT],
                      cwd=os.path.join(ROOT, "auth-service"), env=env)
golog = open(os.path.join(EV, "log_servidor_go.txt"), "w")
BIN = os.path.join(TMP, "conectapyme-server")
subprocess.run(["go", "build", "-o", BIN, "./cmd/server"], cwd=os.path.join(ROOT, "app-go"), check=True)
def arrancar_go(puerto, sin_confianza=False, **extra):
    e = dict(env, LISTEN_ADDR=f"127.0.0.1:{puerto}", **extra)
    if sin_confianza:  # sin AUTH_CA_FILE ni SSL_CERT_FILE: el certificado de FastAPI no es de confianza para este proceso
        e.pop("AUTH_CA_FILE", None); e.pop("SSL_CERT_FILE", None)
    p = subprocess.Popen([BIN], env=e, stderr=golog, stdout=golog)
    esperar(f"https://127.0.0.1:{puerto}/usuarios")
    return p
assert esperar("https://127.0.0.1:9000/docs")
go = arrancar_go(8080)

S = "https://127.0.0.1:8080"
SVC = {"X-Service-Key": KEY}
out, results, bloques = [], [], {}
def mask(s):
    s = str(s)
    for n, p in P.items(): s = s.replace(p, f"<pwd-{n}>")
    s = s.replace(MKEY, "<clave-AES>").replace(KEY, "<clave-servicio>")
    return s
def log(line=""): out.append(mask(line)); print(mask(line))

def show(r):
    try: body = r.json()
    except Exception: body = r.text
    if isinstance(body, dict) and "token" in body: body = {**body, "token": "<token-redactado>"}
    return f"HTTP {r.status_code} -> {json.dumps(body, ensure_ascii=False)}"

def test(pid, req, accion, esperado, fn):
    n0 = len(out)
    log(f"[{pid}] {accion}")
    log(f"    Requisito/Control: {req}")
    log(f"    Resultado esperado: {esperado}")
    ok, detalle = fn()
    log(f"    Resultado obtenido: {detalle}")
    log(f"    Estado: {'APROBADA' if ok else 'FALLIDA'}\n")
    bloques[pid] = out[n0:]; del out[n0:]
    results.append({"id": pid, "req": req, "accion": accion, "esperado": esperado, "obtenido": mask(detalle), "estado": "Aprobada" if ok else "Fallida"})

# --- preparación: cuentas semilla creadas con la clave de servicio (no con la API pública)
for u, rol in (("admin", "administrador"), ("ana", "empleado"), ("luis", "empleado"), ("inactivo", "empleado"), ("bloq", "empleado"), ("temporal", "empleado")):
    r = httpx.post("https://127.0.0.1:9000/usuarios", headers=SVC, json={"usuario": u, "password": P[u], "rol": rol})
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
    r = httpx.post(f"{S}/usuarios", headers=H("ana"), json={"usuario": "intruso", "password": "Abcdef12", "rol": "empleado", "nombre": "Intruso", "correo": "intruso@ejemplo.test"})
    return r.status_code == 403, show(r)
test("PS-03", "RF-SEC-02 / C-02", "Empleado intenta registrar un usuario nuevo", "HTTP 403, operación denegada", ps03)

def ps04():
    r = httpx.post(f"{S}/usuarios", headers=H("admin"), json={"usuario": "nuevo", "password": "Abcdef12", "rol": "empleado", "nombre": "Nuevo", "correo": "nuevo@ejemplo.test"})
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
    r = httpx.post(f"{S}/usuarios", headers=H("admin"), json={"usuario": "debil", "password": "12345", "rol": "empleado", "nombre": "Debil", "correo": "debil@ejemplo.test"})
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


# ===== C-06 / C-08 y medidas adicionales (se ejecutan antes de detener FastAPI en PS-16)
def ps18():
    import ssl, socket
    ctx = ssl.create_default_context(cafile=CERT)
    with socket.create_connection(("127.0.0.1", 8080), timeout=3) as sk, ctx.wrap_socket(sk, server_hostname="127.0.0.1") as t:
        ver, cif = t.version(), t.cipher()[0]
    viejo = ssl.SSLContext(ssl.PROTOCOL_TLS_CLIENT); viejo.check_hostname = False; viejo.verify_mode = ssl.CERT_NONE
    viejo.minimum_version = ssl.TLSVersion.TLSv1; viejo.maximum_version = ssl.TLSVersion.TLSv1_1
    try:
        with socket.create_connection(("127.0.0.1", 8080), timeout=3) as sk, viejo.wrap_socket(sk) as t: rechazo_viejo = False
    except (ssl.SSLError, OSError): rechazo_viejo = True
    try:
        r = httpx.get("http://127.0.0.1:8080/usuarios", timeout=3); plano = f"HTTP {r.status_code}"; plano_ok = r.status_code == 400
    except httpx.HTTPError as e: plano = type(e).__name__; plano_ok = True
    # el servidor Go NO confía en un certificado desconocido: sin AUTH_CA_FILE no logra hablar con FastAPI (falla cerrada)
    g = arrancar_go(8083, sin_confianza=True)
    try: r3 = httpx.post("https://127.0.0.1:8083/login", json={"usuario": "ana", "password": P["ana"]}, timeout=6)
    finally: g.terminate(); g.wait()
    ok = ver in ("TLSv1.2", "TLSv1.3") and rechazo_viejo and plano_ok and r3.status_code == 503
    return ok, (f"conexión verificada con el certificado de prueba: {ver}, cifrado {cif}; cliente limitado a TLS 1.0/1.1 rechazado={rechazo_viejo}; "
                f"petición HTTP sin cifrar al puerto 8080: {plano}; Go sin confiar en la CA de FastAPI -> login {show(r3)}")
test("PS-18", "RF-SEC-06 / C-06 (HTTPS/TLS)", "Verificar que el tráfico exige TLS 1.2+, rechaza HTTP plano y que Go valida el certificado de FastAPI", "TLS 1.2/1.3 activo; HTTP plano y TLS antiguo rechazados; certificado no confiable = 503", ps18)

def ps19():
    res = [login("bloq", "ClaveIncorrecta1").status_code for _ in range(5)]
    sexto = login("bloq")  # contraseña CORRECTA, pero la cuenta ya está bloqueada
    fantasma = [login("no_existe_xyz", "ClaveIncorrecta1").status_code for _ in range(6)]
    c = sqlite3.connect(DB); c.execute("UPDATE intentos SET bloqueado_hasta = 1"); c.commit(); c.close()  # simula el paso del tiempo de bloqueo
    despues = login("bloq")
    ok = res == [401] * 5 and sexto.status_code == 429 and fantasma[-1] == 429 and fantasma[0] == 401 and despues.status_code == 200
    return ok, (f"5 intentos con clave incorrecta: {res}; 6.º con la clave correcta: {show(sexto)}; usuario inexistente se comporta igual: {fantasma}; "
                f"tras vencer el bloqueo, login correcto: HTTP {despues.status_code}")
test("PS-19", "RF-SEC-01 / C-01 (bloqueo por intentos fallidos)", "Fallar 5 veces el inicio de sesión de una cuenta y volver a intentar con la contraseña correcta", "Intentos 1-5 HTTP 401; el 6.º HTTP 429 aunque la clave sea correcta; tras el tiempo de bloqueo se permite el acceso", ps19)

def ps20():
    global go
    t = login("ana").json()["token"]; hd = {"Authorization": f"Bearer {t}"}
    cid = httpx.post(f"{S}/conversaciones", headers=hd, json={"con": "luis"}).json()["id"]
    httpx.post(f"{S}/conversaciones/{cid}/mensajes", headers=hd, json={"contenido": "TEXTO-SECRETO-PERSISTENTE-4471"})
    crudo = open(DATA, "rb").read()
    sin_claro = b"TEXTO-SECRETO-PERSISTENTE-4471" not in crudo and b"ana" not in crudo
    perm = oct(os.stat(DATA).st_mode & 0o777)
    go.terminate(); go.wait(); go = arrancar_go(8080)  # reinicio del servidor: la memoria se pierde, el archivo no
    tl = login("luis").json()["token"]
    rec = httpx.get(f"{S}/conversaciones/{cid}/mensajes", headers={"Authorization": f"Bearer {tl}"})
    recuperado = rec.status_code == 200 and any(m["contenido"] == "TEXTO-SECRETO-PERSISTENTE-4471" for m in rec.json())
    mala = subprocess.run([BIN], env=dict(env, MESSAGES_KEY=secrets.token_hex(32), LISTEN_ADDR="127.0.0.1:8084"), capture_output=True, text=True, timeout=10)
    clave_mala = mala.returncode != 0 and "descifrar" in mala.stderr
    return sin_claro and perm == "0o600" and recuperado and clave_mala, (
        f"archivo cifrado ({len(crudo)} bytes) sin el texto del mensaje ni nombres de usuario={sin_claro}, permisos {perm}; tras reiniciar el servidor el destinatario lee el mensaje: HTTP {rec.status_code}, recuperado={recuperado}; "
        f"arranque con otra clave: código de salida {mala.returncode} (\"{mala.stderr.strip().splitlines()[-1][20:]}\")")
test("PS-20", "RF-SEC-06 / C-08 (cifrado de mensajes en reposo)", "Guardar un mensaje, inspeccionar el archivo de datos, reiniciar el servidor y arrancar con una clave incorrecta", "Archivo sin texto plano (AES-256-GCM); mensaje recuperado tras reiniciar; clave incorrecta impide el arranque", ps20)

def ps21():
    global go
    ra = httpx.post(f"{S}/respaldos", headers={"Authorization": "Bearer " + login("ana").json()["token"]})
    sin_sesion = httpx.post(f"{S}/respaldos")
    td = login("admin").json()["token"]; ha = {"Authorization": f"Bearer {td}"}
    r = httpx.post(f"{S}/respaldos", headers=ha)
    nombre = r.json().get("archivo", ""); ruta = os.path.join(BKP, nombre)
    perm_f = oct(os.stat(ruta).st_mode & 0o777) if nombre else "-"; perm_d = oct(os.stat(BKP).st_mode & 0o777)
    sin_claro = nombre and b"TEXTO-SECRETO-PERSISTENTE-4471" not in open(ruta, "rb").read()
    # restauración: un servidor nuevo, solo con el respaldo y la clave, recupera las conversaciones
    g = arrancar_go(8085, DATA_FILE=ruta)
    try:
        tl = httpx.post("https://127.0.0.1:8085/login", json={"usuario": "luis", "password": P["luis"]}).json()["token"]
        cs = [i for i in range(1, 15) if httpx.get(f"https://127.0.0.1:8085/conversaciones/{i}/mensajes", headers={"Authorization": f"Bearer {tl}"}).status_code == 200]
    finally: g.terminate(); g.wait()
    ok = (ra.status_code == 403 and sin_sesion.status_code == 401 and r.status_code == 201 and perm_f == "0o600"
          and perm_d == "0o700" and sin_claro and len(cs) > 0)
    return ok, (f"empleado: {show(ra)}; sin sesión: HTTP {sin_sesion.status_code}; administrador: {show(r)}; permisos del archivo {perm_f} y de la carpeta {perm_d}; "
                f"respaldo sin texto plano={bool(sin_claro)}; restauración en un servidor nuevo: conversaciones legibles {cs}")
test("PS-21", "RF-SEC-06 / C-08 (respaldos protegidos) y C-02", "Crear un respaldo como empleado y como administrador, revisar permisos y restaurarlo", "Empleado 403, sin sesión 401, administrador 201; archivo 0600 en carpeta 0700, cifrado y restaurable", ps21)

def ps22():
    g = arrancar_go(8081, RATE_LIMIT_PER_MIN="5")
    try:
        u = "https://127.0.0.1:8081/usuarios"
        codigos = [httpx.get(u).status_code for _ in range(8)]
        otro = httpx.Client(transport=httpx.HTTPTransport(local_address="127.0.0.2")).get(u).status_code  # otro cliente (IP distinta)
    finally: g.terminate(); g.wait()
    return codigos[:5] == [401] * 5 and codigos[5:] == [429] * 3 and otro == 401, (
        f"límite configurado: 5 por minuto y por IP. 8 peticiones desde 127.0.0.1 -> {codigos}; una IP distinta (127.0.0.2) sigue atendida: HTTP {otro}")
test("PS-22", "RNF de disponibilidad / abuso (medida complementaria a C-01)", "Superar el límite de peticiones por minuto desde una misma IP", "Dentro del límite se atiende; después HTTP 429; otra IP no se afecta", ps22)

def ps23():
    t0 = login("temporal").json()["token"]
    H = lambda u: {"Authorization": "Bearer " + login(u).json()["token"]}  # sesiones nuevas (las anteriores vencieron en PS-11)
    p = httpx.patch(f"{S}/usuarios/temporal", headers=H("ana"), json={"rol": "administrador"})
    debil = httpx.patch(f"{S}/usuarios/temporal", headers=H("admin"), json={"password": "123"})
    nueva = "Nv" + secrets.token_hex(5) + "7"; P["temporal_nueva"] = nueva
    ok1 = httpx.patch(f"{S}/usuarios/temporal", headers=H("admin"), json={"password": nueva, "rol": "empleado"})
    vieja_sesion = httpx.get(f"{S}/usuarios", headers={"Authorization": f"Bearer {t0}"})
    vieja_clave = login("temporal"); nueva_clave = login("temporal", nueva)
    ok = (p.status_code == 403 and debil.status_code == 422 and ok1.status_code == 200 and vieja_sesion.status_code == 401
          and vieja_clave.status_code == 401 and nueva_clave.status_code == 200)
    return ok, (f"empleado intenta modificar: HTTP {p.status_code}; contraseña débil: HTTP {debil.status_code}; administrador cambia la contraseña: HTTP {ok1.status_code}; "
                f"sesión anterior: HTTP {vieja_sesion.status_code}; clave anterior: HTTP {vieja_clave.status_code}; clave nueva: HTTP {nueva_clave.status_code}")
test("PS-23", "RF-SEC-02 / C-02 y C-03 (modificar usuario)", "Modificar la contraseña de un usuario como empleado (denegado) y como administrador", "Empleado 403; débil 422; admin 200 y las sesiones previas dejan de valer", ps23)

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
results.sort(key=lambda r: r["id"])
for r in results: out += bloques[r["id"]]   # la salida final queda ordenada por identificador
log("RESUMEN: " + ", ".join(f"{r['id']}={r['estado']}" for r in results))
open(os.path.join(EV, "salida_pruebas.txt"), "w").write("\n".join(out))
os.path.exists(DB) and os.remove(DB)  # la BD de prueba no se conserva
shutil.rmtree(TMP, ignore_errors=True)  # certificado, claves de prueba, datos y respaldos temporales
json.dump(results, open(os.path.join(EV, "resultados.json"), "w"), ensure_ascii=False, indent=1)
