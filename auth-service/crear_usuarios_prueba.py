"""Crea los usuarios de prueba ficticios (admin, ana, luis) en el servicio de autenticación.
Uso, desde auth-service:  python crear_usuarios_prueba.py
La contraseña se pide por teclado (o se lee de SEED_PASSWORD) y nunca queda en el repositorio."""
import getpass
import os

from dotenv import load_dotenv

load_dotenv(os.environ.get("ENV_FILE", "../.env"))

import main  # noqa: E402  (necesita las variables ya cargadas)
from fastapi import HTTPException  # noqa: E402

password = os.environ.get("SEED_PASSWORD") or getpass.getpass(
    "Contraseña para los usuarios de prueba (8+ caracteres, letras y números): ")

for usuario, rol in (("admin", "administrador"), ("ana", "empleado"), ("luis", "empleado")):
    try:
        main.crear(main.NuevoUsuario(usuario=usuario, password=password, rol=rol), main.SERVICE_KEY)
        print(f"Creado: {usuario} ({rol})")
    except HTTPException as e:
        print(f"{usuario}: {e.detail}")
