#!/usr/bin/env python3
import base64, re, requests
BASE = "http://127.0.0.1:33006/"
s = requests.Session()
r = s.get(BASE, timeout=10)
cap = s.cookies.get("captcha")
csrf = re.search(r'name="csrf_token"[^>]*value="([^"]+)"', r.text).group(1)
raw = base64.b64decode(cap)
print("cap=%s len=%d" % (cap, len(raw)))

def probe(tag, ct):
    # keep session cookie in jar, only swap captcha
    s.cookies.set("captcha", ct, domain="127.0.0.1", path="/")
    data = {"csrf_token": csrf, "username": "map_u", "captcha": "zzzz"}
    resp = s.post(BASE, data=data, timeout=10, allow_redirects=False)
    print("%-14s status=%s body=%r" % (tag, resp.status_code, resp.text[:60].replace("\n", " ")))

probe("orig", base64.b64encode(raw).decode())
for off in (0, 15, 16, 31):
    t = bytearray(raw); t[off] ^= 0x01
    probe("flip[%02d]" % off, base64.b64encode(bytes(t)).decode())
for v in (0x00, 0x02, 0x10, 0xff):
    t = bytearray(raw); t[15] = v
    probe("C0last=0x%02x" % v, base64.b64encode(bytes(t)).decode())
probe("trunc-16", base64.b64encode(raw[:16]).decode())
probe("append-zero-blk", base64.b64encode(raw + b"\x00" * 16).decode())
