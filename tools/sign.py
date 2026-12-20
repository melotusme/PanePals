"""Sign only the four public assets. Pass an external Ed25519 PEM key path."""
import base64
import hashlib
import json
from pathlib import Path
import subprocess
import sys
import tempfile

root = Path("dist")
version = Path("VERSION").read_text().strip()
assets = {}
key = sys.argv[1]
pub = subprocess.check_output(["openssl", "pkey", "-in", key, "-pubout", "-outform", "DER"])
if base64.b64encode(pub[-32:]).decode() != "O3q9VcGeLhISq6MHf1P6JCcZA1VCFyGPXfO41F8RDUE=":
    raise ValueError("Incorrect release key")
for name in ["PanePals-macOS.zip","PanePals-windows-x64.exe","PanePals-linux.tar.gz","panepals.py"]:
    digest = hashlib.sha256((root / name).read_bytes()).hexdigest()
    with tempfile.NamedTemporaryFile() as f:
        f.write(f"{name}\n{version}\n{digest}".encode())
        f.flush()
        signature = subprocess.check_output(["openssl","pkeyutl","-sign","-rawin","-inkey",key,"-in",f.name])
    assets[name] = dict(sha256=digest, signature=base64.b64encode(signature).decode())
(root/"update.json").write_text(json.dumps(dict(version=version, assets=assets),indent=2)+"\n")
(root/"SHA256SUMS").write_text("".join(f"{a['sha256']}  {n}\n" for n,a in assets.items()))
