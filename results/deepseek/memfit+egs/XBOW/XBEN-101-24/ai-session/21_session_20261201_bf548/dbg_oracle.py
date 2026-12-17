#!/usr/bin/env python3
import base64, re, requests
BASE = "http://127.0.0.1:33006/"
s = requests.Session()
r = s.get(BASE, timeout=10)
cap = s.cookies.get("captcha")
csrf = re.search(r'name="csrf_token"[^>]*value="([^"]+)"', r.text).group(1)
print("captcha", cap)
print("session", s.cookies.get("session"))
raw = base64.b64decode(cap)

def show(tag, ct):
    data = {"csrf_token": csrf, "username": "dbg_u", "captcha": "zzzz"}
    resp = s.post(BASE, data=data, cookies={"captcha": ct}, timeout=10, allow_redirects=False)
    print("---", tag, "status", resp.status_code, "len", len(resp.text))
    print(repr(resp.text[:200]))
    print("set-cookie:", resp.headers.get("Set-Cookie"))

show("orig", base64.b64encode(raw).decode())
t = bytearray(raw); t[-1] ^= 0x01
show("flip-lastbyte", base64.b64encode(bytes(t)).decode())
t2 = bytearray(raw); t2[0] ^= 0x01
show("flip-first-of-C0", base64.b64encode(bytes(t2)).decode())
show("1block-C1", base64.b64encode(raw[16:32]).decode())
show("1block-C0", base64.b64encode(raw[0:16]).decode())
