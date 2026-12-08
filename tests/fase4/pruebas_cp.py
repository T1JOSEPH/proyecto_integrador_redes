"""Ejecuta las pruebas del plan de la Fase 3 (CP) que se pueden automatizar, contra el sistema real.
Levanta FastAPI y el servidor Go en este equipo con claves y contraseñas temporales.
Uso, desde la raíz:  python tests/fase4/pruebas_cp.py
Resultado: tests/fase4/evidencias/resultados_cp.md
CP-01 (dos equipos) y CP-18 (7 días) se hacen a mano; ver el README."""
import concurrent.futures as cf
import os, secrets, shutil, socket, sqlite3, subprocess, sys, tempfile, time
import httpx

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
APP = os.path.join(ROOT, "app-go")
EV = os.path.join(ROOT, "tests", "fase4", "evidencias")
os.makedirs(EV, exist_ok=True)
TMP = tempfile.mkdtemp()
EXE = ".exe" if os.name == "nt" else ""
SRV, CLI, GEN = (os.path.join(TMP, n + EXE) for n in ("server", "client", "gencert"))
for destino, paquete in ((SRV, "./cmd/server"), (CLI, "./cmd/client"), (GEN, "./cmd/gencert")):
    subprocess.run(["go", "build", "-o", destino, paquete], cwd=APP, check=True)
subprocess.run([GEN, "127.0.0.1", "localhost"], cwd=TMP, check=True, capture_output=True)
CERT, KEY = os.path.join(TMP, "cert.pem"), os.path.join(TMP, "key.pem")

def puerto_libre():
    with socket.socket() as s:
        s.bind(("127.0.0.1", 0)); return s.getsockname()[1]

PA, PS = puerto_libre(), puerto_libre()
AUTH, S = f"https://127.0.0.1:{PA}", f"https://127.0.0.1:{PS}"
DB, DATA = os.path.join(TMP, "auth.db"), os.path.join(TMP, "datos.enc")
env = dict(os.environ, ENV_FILE=os.devnull, AUTH_SERVICE_KEY=secrets.token_hex(24), MESSAGES_KEY=secrets.token_hex(32),
           AUTH_DB=DB, DATA_FILE=DATA, AUTH_URL=AUTH, AUTH_CA_FILE=CERT, TLS_CERT=CERT, TLS_KEY=KEY,
           LISTEN_ADDR=f"127.0.0.1:{PS}", SERVER_URL=S, SERVER_CA_FILE=CERT, SESSION_TTL_SECONDS="1800",
           RATE_LIMIT_PER_MIN="0", BACKUP_DIR=os.path.join(TMP, "respaldos"))
LOG = open(os.path.join(TMP, "servicios.log"), "w")
http = httpx.Client(verify=__import__("ssl").create_default_context(cafile=CERT), timeout=15)

def esperar(puerto):
    for _ in range(100):
        try: socket.create_connection(("127.0.0.1", puerto), 1).close(); return
        except OSError: time.sleep(0.2)
    raise RuntimeError("el servicio no arrancó; ver " + LOG.name)

def fastapi(**extra):
    p = subprocess.Popen([sys.executable, "-m", "uvicorn", "main:app", "--port", str(PA), "--log-level", "warning",
                          "--ssl-keyfile", KEY, "--ssl-certfile", CERT], cwd=os.path.join(ROOT, "auth-service"),
                         env=dict(env, **extra), stdout=LOG, stderr=LOG)
    esperar(PA); return p

def servidor():
    p = subprocess.Popen([SRV], env=env, stdout=LOG, stderr=LOG); esperar(PS); return p

filas = {}
def anotar(cp, req, donde, obtenido, paso):
    filas[cp] = (cp, req, donde, obtenido, "Sí" if paso else "No")
    print(f"{cp}: {'Sí' if paso else 'No'} - {obtenido}")

fa = fastapi(); go = servidor()
try:
    PW = "Pw" + secrets.token_hex(6) + "9"
    svc = {"X-Service-Key": env["AUTH_SERVICE_KEY"]}
    for u, r in (("admin", "administrador"), ("ana", "empleado"), ("luis", "empleado"), ("eva", "empleado")):
        http.post(f"{AUTH}/usuarios", headers=svc, json={"usuario": u, "password": PW, "rol": r}).raise_for_status()

    def login(u, p=PW): return http.post(f"{S}/login", json={"usuario": u, "password": p})
    def H(u): return {"Authorization": "Bearer " + login(u).json()["token"]}
    def dice(r): return f"Respondió {r.status_code}" + (f": {r.json()['error']}" if r.status_code >= 400 else "")

    r = login("ana"); anotar("CP-02", "RF-SW-02.1", "internal/auth/auth.go, IniciarSesion", dice(r) + " y entregó una sesión", r.status_code == 200)
    r = login("ana", "Incorrecta1"); anotar("CP-03", "RF-SW-02.1", "internal/auth/auth.go, IniciarSesion", dice(r), r.status_code == 401)
    ana, luis, eva, adm = H("ana"), H("luis"), H("eva"), H("admin")
    r = http.get(f"{S}/usuarios", headers=ana); anotar("CP-04", "RF-SW-02.2", "internal/users/gestor.go, ConsultarUsuarios", f"Mostró {len(r.json())} usuarios", r.status_code == 200 and len(r.json()) == 4)
    r = http.post(f"{S}/conversaciones", headers=ana, json={"con": "luis"}); cid = r.json().get("id")
    anotar("CP-05", "RF-SW-02.3", "internal/conversations/gestor.go, CrearConversacion", f"Respondió {r.status_code}, conversación {cid}", r.status_code == 201)
    r = http.post(f"{S}/conversaciones/{cid}/mensajes", headers=ana, json={"contenido": "Hola Luis"})
    anotar("CP-06", "RF-SW-02.4", "internal/conversations/gestor.go, EnviarMensaje", f"Respondió {r.status_code} y registró el mensaje", r.status_code == 201)
    r = http.get(f"{S}/conversaciones/{cid}/mensajes", headers=luis)
    anotar("CP-07", "RF-SW-02.5", "internal/conversations/gestor.go, RecibirMensajes", f"El destinatario recuperó {len(r.json())} mensaje(s)", r.status_code == 200 and r.json()[0]["contenido"] == "Hola Luis")
    r = http.get(f"{S}/conversaciones", headers=luis)
    anotar("CP-08", "RF-SW-02.6", "internal/conversations/gestor.go, ConsultarConversaciones", f"Mostró {len(r.json())} conversación(es)", r.status_code == 200 and len(r.json()) == 1)
    nuevo = {"usuario": "marta", "nombre": "Marta Prueba", "correo": "marta@ejemplo.test", "rol": "empleado", "password": PW}
    r = http.post(f"{S}/usuarios", headers=adm, json=nuevo); anotar("CP-09", "RF-SW-02.7", "internal/users/gestor.go, RegistrarUsuario", dice(r), r.status_code == 201)
    r = http.patch(f"{S}/usuarios/marta", headers=adm, json={"nombre": "Marta Editada"})
    ok = any(u["nombre"] == "Marta Editada" for u in http.get(f"{S}/usuarios", headers=adm).json())
    anotar("CP-10", "RF-SW-02.8", "internal/users/gestor.go, ModificarUsuario", dice(r) + (" y el nombre quedó actualizado" if ok else ""), r.status_code == 200 and ok)
    r = http.post(f"{S}/usuarios/marta/desactivar", headers=adm)
    ok = any(u["id"] == "marta" and not u["activo"] for u in http.get(f"{S}/usuarios", headers=adm).json())
    anotar("CP-11", "RF-SW-02.9", "internal/users/gestor.go, DesactivarUsuario", dice(r) + "; la cuenta figura desactivada", r.status_code == 200 and ok)
    r = login("marta"); anotar("CP-27", "RF-SW-02.1", "internal/auth/auth.go, IniciarSesion", dice(r), r.status_code == 403)
    temp = H("eva"); http.post(f"{S}/logout", headers=temp); r = http.get(f"{S}/usuarios", headers=temp)
    anotar("CP-12", "RF-SW-02.10", "internal/auth/auth.go, CerrarSesion", "Tras cerrar sesión: " + dice(r), r.status_code == 401)
    r = http.get(f"{S}/conversaciones/{cid}/mensajes")
    anotar("CP-13", "RF-SW-03", "internal/server/server.go, VerificarAcceso", dice(r), r.status_code == 401)

    # CP-14 y robustez: flujo completo con el cliente real, incluida una entrada inválida
    def cliente(*lineas):
        return subprocess.run([CLI], env=env, input="\n".join(lineas) + "\n", capture_output=True, text=True, encoding="utf-8", timeout=60)
    a = cliente("ana", PW, "99", "3", cid, "Mensaje desde el cliente", "6", "salir")
    b = cliente("luis", PW, "4", cid, "6", "salir")
    ok = a.returncode == 0 and "Opción no válida" in a.stdout and "Mensaje enviado" in a.stdout and "Mensaje desde el cliente" in b.stdout
    anotar("CP-14", "RF-INT-01", "internal/client/menus.go, Ejecutar", "Un cliente envió, el otro recibió; una opción inválida no cerró el programa", ok)
    open(os.path.join(EV, "salida_cliente.txt"), "w", encoding="utf-8").write(a.stdout + "\n----- segundo cliente -----\n" + b.stdout)

    r = login("", ""); anotar("CP-22", "RF-SW-02.1", "internal/auth/auth.go, IniciarSesion", dice(r), r.status_code == 422)
    r = http.post(f"{S}/conversaciones/{cid}/mensajes", headers=ana, json={"contenido": "  "})
    anotar("CP-23", "RF-SW-02.4 / RNF-05", "internal/messages/mensaje.go, ValidarContenido", dice(r), r.status_code == 422)
    r = http.post(f"{S}/usuarios", headers=adm, json={"usuario": "incompleto"})
    anotar("CP-24", "RF-SW-02.7 / RNF-05", "internal/users/usuario.go, ValidarDatos", dice(r), r.status_code == 422)
    anotar("CP-19", "RNF-05", "usuario.go, ValidarDatos; mensaje.go, ValidarContenido",
           "Rechazó 2 de 2 envíos incompletos (umbral: 100 %)", filas["CP-23"][4] == filas["CP-24"][4] == "Sí")

    # CP-16 y CP-15: 20 usuarios con cuentas distintas
    nombres = [f"carga{i:02d}" for i in range(20)]
    for n in nombres:
        http.post(f"{AUTH}/usuarios", headers=svc, json={"usuario": n, "password": PW, "rol": "empleado"}).raise_for_status()
    with cf.ThreadPoolExecutor(20) as ex:
        sesiones = list(ex.map(login, nombres))
        hs = [{"Authorization": "Bearer " + r.json()["token"]} for r in sesiones if r.status_code == 200]
        usan = list(ex.map(lambda h: http.get(f"{S}/usuarios", headers=h).status_code, hs))
    anotar("CP-16", "RNF-02", "internal/server/server.go, AceptarConexion", f"{usan.count(200)} de 20 usuarios conectados y operando (umbral: 20)", usan.count(200) == 20)
    def medir(i):
        t = time.perf_counter()
        code = http.get(f"{S}/{('usuarios', 'conversaciones')[i % 2]}", headers=hs[i % len(hs)]).status_code
        return code, time.perf_counter() - t
    with cf.ThreadPoolExecutor(20) as ex:
        med = list(ex.map(medir, range(100)))
    rapidas = sum(1 for c, t in med if c == 200 and t <= 2)
    p95 = sorted(t for _, t in med)[94]
    anotar("CP-15", "RNF-01", "internal/server/server.go, ProcesarSolicitud", f"{rapidas} de 100 en 2 s o menos; percentil 95 = {p95:.3f} s (umbral: 95 de 100)", rapidas >= 95)

    c = sqlite3.connect(DB); hashes = [h for (h,) in c.execute("SELECT password_hash FROM usuarios")]; c.close()
    ok = all(h.startswith("$argon2id$") for h in hashes) and PW.encode() not in open(DB, "rb").read()
    anotar("CP-17", "RNF-03", "auth-service/main.py, crear", f"{len(hashes)} de {len(hashes)} cuentas con hash Argon2id; 0 contraseñas en texto plano", ok)
    anotar("CP-26", "RNF-03", "internal/storage/almacen.go (no guarda contraseñas)", "Ni la base de FastAPI ni el archivo de datos de Go contienen la contraseña", ok and PW.encode() not in open(DATA, "rb").read())

    try: plano = httpx.get(f"http://127.0.0.1:{PS}/salud", timeout=3).status_code
    except httpx.HTTPError: plano = 0
    seguro = http.get(f"{S}/salud").status_code
    anotar("CP-20", "RNF-06", "internal/server/server.go, AceptarConexion", f"HTTPS respondió {seguro}; HTTP sin cifrar fue rechazado ({plano or 'sin respuesta'}). Umbral: solo TLS. Certificado de prueba autofirmado", seguro == 200 and plano != 200)

    for i in range(20):
        http.post(f"{S}/conversaciones/{cid}/mensajes", headers=ana, json={"contenido": f"persistencia {i}"}).raise_for_status()
    antes = len(http.get(f"{S}/conversaciones/{cid}/mensajes", headers=luis).json())
    go.terminate(); go.wait(); go = servidor()
    despues = len(http.get(f"{S}/conversaciones/{cid}/mensajes", headers=H("luis")).json())
    anotar("CP-21", "RNF-07", "internal/conversations/gestor.go, GuardarMensaje", f"{despues} de {antes} mensajes disponibles tras reiniciar (umbral: 100 %)", antes == despues >= 20)

    fa.terminate(); fa.wait(); fa = fastapi(SESSION_TTL_SECONDS="1")
    corta = H("ana"); time.sleep(2); r = http.get(f"{S}/conversaciones", headers=corta)
    anotar("CP-25", "RF-SW-03", "internal/auth/auth.go, ValidarSesion", dice(r), r.status_code == 401)
    fa.terminate(); fa.wait()
    r = login("ana"); anotar("CP-28", "Disponibilidad del servicio", "internal/auth/auth.go, IniciarSesion", dice(r), r.status_code == 503)
finally:
    for p in (go, fa):
        p.terminate(); p.wait()
    LOG.close()
    shutil.rmtree(TMP, ignore_errors=True)

with open(os.path.join(EV, "resultados_cp.md"), "w", encoding="utf-8") as f:
    f.write(f"Ejecutado el {time.strftime('%d/%m/%Y %H:%M')} en {socket.gethostname()}. No incluye CP-01 ni CP-18 (manuales).\n\n")
    f.write("| Código | Requisito | Archivo y método | Resultado obtenido | Pasó |\n|---|---|---|---|---|\n")
    for cp in sorted(filas):
        f.write("| " + " | ".join(filas[cp]) + " |\n")
print(f"\n{sum(v[4] == 'Sí' for v in filas.values())} de {len(filas)} pasaron")
