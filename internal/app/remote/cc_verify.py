# Confirm this worker's own SSH socket before publishing the SOCKS listener.
import os, re, subprocess, sys

client, port, server, local = os.environ["SSH_CONNECTION"].split()
out = subprocess.check_output(["ss", "-Htin", "state", "established",
    "( sport = :" + local + " and dport = :" + port + " )"], text=True)
rows = out.splitlines()
for i, row in enumerate(rows[:-1]):
    if row.split()[-1].replace("[", "").replace("]", "") == client + ":" + port:
        if re.match(r"^\s*" + sys.argv[1] + r"\b", rows[i+1]):
            print("VERIFIED")
            sys.stdin.read()
            sys.exit(0)
sys.exit(1)
