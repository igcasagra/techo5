#!/bin/bash
# Mostra uma expressao do rosto na Echo por ~20 s: sonolento | alerta | confuso | feliz | desligar
# A chave da API chega pela entrada padrao e nao e exibida nem gravada.
# Uso (PowerShell):  ssh -i ... root@172.16.20.71 "cat /data/misc/techo5/psk" | ssh oci "bash /tmp/rosto.sh alerta"
set -eu
case "${1:-}" in
  sonolento) OPC=Sleepy ;;
  alerta)    OPC=Alert ;;
  confuso)   OPC=Confused ;;
  feliz)     OPC=Happy ;;
  desligar)  OPC=Off ;;
  *) echo "Uso: rosto.sh sonolento|alerta|confuso|feliz|desligar"; exit 1 ;;
esac
D=$(mktemp -d); trap 'rm -rf "$D"' EXIT
cat > "$D/r.py" <<'PY'
import asyncio, sys
from aioesphomeapi import APIClient

async def main():
    opc = sys.argv[1]
    chave = sys.stdin.read().strip().lstrip("\ufeff").strip()
    cli = APIClient("100.112.129.54", 6053, "", noise_psk=chave)
    await cli.connect(login=True)
    try:
        ents, _ = await cli.list_entities_services()
        sel = next((e for e in ents if e.name == "Face preview"), None)
        if sel is None:
            print("ERRO: a Echo ainda nao tem o seletor 'Face preview' (binario antigo?)")
            return
        cli.select_command(sel.key, opc)
        await asyncio.sleep(1)
        print("OK:", opc)
    finally:
        await cli.disconnect()

asyncio.run(main())
PY
DOCKER=docker; docker info >/dev/null 2>&1 </dev/null || DOCKER="sudo docker"
$DOCKER run --rm -i --network host -v "$D:/s:ro,Z" python:3.13-slim \
  sh -c "pip install -q --root-user-action=ignore --disable-pip-version-check aioesphomeapi </dev/null && python /s/r.py $OPC"
