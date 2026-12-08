"""CP-18 (RNF-04): consulta /salud cada minuto y calcula la disponibilidad.
Uso:  python tests/fase4/disponibilidad.py http://IP_DEL_SERVIDOR:8080 [ruta_cert.pem]
Se puede detener con Ctrl+C y volver a lanzar: el registro se acumula. El equipo no debe suspenderse."""
import csv, datetime as dt, os, ssl, sys, time, urllib.request

if len(sys.argv) < 2:
    sys.exit(__doc__)
url = sys.argv[1].rstrip("/") + "/salud"
ctx = ssl.create_default_context(cafile=sys.argv[2]) if len(sys.argv) > 2 else None
ruta = os.path.join(os.path.dirname(os.path.abspath(__file__)), "evidencias", "disponibilidad.csv")
os.makedirs(os.path.dirname(ruta), exist_ok=True)
while True:
    try:
        with urllib.request.urlopen(url, timeout=5, context=ctx) as r:
            ok = int(r.status == 200)
    except OSError:
        ok = 0
    with open(ruta, "a", newline="") as f:
        csv.writer(f).writerow([dt.datetime.now().isoformat(timespec="seconds"), ok])
    with open(ruta) as f:
        filas = list(csv.reader(f))
    total, arriba = len(filas), sum(int(x[1]) for x in filas)
    print(f"{filas[-1][0]}  {'OK' if ok else 'CAIDO'}  disponibilidad {100 * arriba / total:.2f} % "
          f"({total} muestras desde {filas[0][0]}; umbral 99 % en 7 días = 10080 muestras)")
    time.sleep(60)
