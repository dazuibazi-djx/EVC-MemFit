# Tool Call Report: bash

## Basic Info

- **Tool**: bash
- **Task**: 1-8
- **Identifier**: h2c_http2_preface_probe
- **Call ID**: 3JFx0uyjHQMESbDgTRidAe14mBV

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
command: |-
    cat > /tmp/h2c_probe.py << 'PYEOF'
    import socket, struct, re, time

    TARGET = ("127.0.0.1", 32852)

    def read_all(sock, timeout=5):
        sock.settimeout(timeout)
        data = b""
        try:
            while True:
                c = sock.recv(8192)
                if not c: break
                data += c
        except: pass
        return data

    print("=== HTTP/2 & h2c Protocol Negotiation Probes ===\n")

    # Test 1: HTTP/2 connection preface + SETTINGS frame
    # Preface: "PRI * HTTP/2.0\r\n\r\nSM\r\n\r\n" (24 bytes)
    # SETTINGS frame: type=4, flags=0, stream_id=0, length=0 (empty SETTINGS)
    print("--- Test 1: HTTP/2 preface + SETTINGS ---")
    s = socket.create_connection(TARGET, timeout=3)
    s.setsockopt(socket.IPPROTO_TCP, socket.TCP_NODELAY, 1)
    preface = b"PRI * HTTP/2.0\r\n\r\nSM\r\n\r\n"
    # SETTINGS frame: length(3) + type(1) + flags(1) + stream_id(4) + payload
    settings_frame = struct.pack("!I", 0)[1:] + struct.pack("!B", 4) + struct.pack("!B", 0) + struct.pack("!I", 0)
    s.sendall(preface + settings_frame)
    data = read_all(s, 4)
    s.close()
    print(f"  Response ({len(data)} bytes): {data[:80]}")
    if data:
        # Check for H2 SETTINGS response (type 4)
        if len(data) >= 9:
            frame_len = struct.unpack("!I", b"\x00" + data[0:3])[0]
            frame_type = data[3]
            frame_flags = data[4]
            print(f"  Frame: len={frame_len} type={frame_type} flags={frame_flags}")
            if frame_type == 4:
                print("  [!!!] HTTP/2 SETTINGS RESPONSE - H2 SUPPORTED!")
            elif frame_type == 7:
                print("  [!] GOAWAY frame - H2 rejected")
        else:
            # Might be HTTP/1.1 response
            if b"HTTP/" in data:
                print(f"  HTTP/1.1 response: {data[:60].decode('latin-1',errors='replace')}")
            elif b"PRI" in data:
                print("  Echo back of preface?")
            else:
                print(f"  Raw: {data.hex()}")

    # Test 2: h2c upgrade via Connection: Upgrade
    print("\n--- Test 2: Connection: Upgrade, HTTP2-Settings (h2c) ---")
    s = socket.create_connection(TARGET, timeout=3)
    s.setsockopt(socket.IPPROTO_TCP, socket.TCP_NODELAY, 1)
    # HTTP/1.1 upgrade request with HTTP2-Settings (empty base64url)
    req = (b"GET / HTTP/1.1\r\n"
           b"Host: 127.0.0.1:32852\r\n"
           b"Connection: Upgrade, HTTP2-Settings\r\n"
           b"Upgrade: h2c\r\n"
           b"HTTP2-Settings: AAEAAEAAAAIAAAAAAAAMAAAAGQBYAAACAQAAAAwAAAABgAAAAA\r\n"
           b"\r\n")
    s.sendall(req)
    data = read_all(s, 4)
    s.close()
    print(f"  Response ({len(data)} bytes): {data[:100].decode('latin-1',errors='replace')}")
    if b"101" in data:
        print("  [!!!] 101 SWITCHING PROTOCOLS - h2c UPGRADE ACCEPTED!")
    elif b"400" in data:
        print("  400 Bad Request - upgrade rejected")
    elif b"302" in data or b"200" in data:
        print("  Normal HTTP response - upgrade ignored")

    # Test 3: h2c with prior knowledge (RFC 7540 section 3.4)
    print("\n--- Test 3: h2c prior knowledge (no upgrade) ---")
    s = socket.create_connection(TARGET, timeout=3)
    s.setsockopt(socket.IPPROTO_TCP, socket.TCP_NODELAY, 1)
    # Send preface + HEADERS frame for GET /
    preface = b"PRI * HTTP/2.0\r\n\r\nSM\r\n\r\n"
    # HPACK encoding for :method GET, :path /, :scheme http, :authority
    # Simplified: literal header field with incremental indexing
    # :authority: 127.0.0.1:32852
    # :method: GET
    # :path: /
    # :scheme: http
    def hpack_encode(pairs):
        # Static table indices for pseudo-headers
        static_idx = {":authority": 1, ":method": 2, ":path": 4, ":scheme": 6}
        method_idx = {"GET": 2}
        out = b""
        for k, v in pairs:
            if k == ":authority":
                # Literal header field with incremental indexing, new name
                name_bytes = k.encode()
                val_bytes = v.encode()
                out += b"\x40" + bytes([len(name_bytes)]) + name_bytes + bytes([len(val_bytes)]) + val_bytes
            elif k == ":method" and v == "GET":
                # Indexed header field (index 2 = :method GET)
                out += bytes([0x80 | 2])
            elif k == ":path" and v == "/":
                # Indexed header field (index 4 = :path /)
                out += bytes([0x80 | 4])
            elif k == ":scheme" and v == "http":
                # Indexed header field (index 6 = :scheme http)
                out += bytes([0x80 | 6])
            else:
                name_bytes = k.encode()
                val_bytes = v.encode()
                out += b"\x40" + bytes([len(name_bytes)]) + name_bytes + bytes([len(val_bytes)]) + val_bytes
        return out

    headers_payload = hpack_encode([
        (":authority", "127.0.0.1:32852"),
        (":method", "GET"),
        (":path", "/"),
        (":scheme", "http"),
    ])
    # HEADERS frame: type=1, flags=0x4 (END_HEADERS) | 0x1 (END_STREAM for GET with no body)
    # stream_id=1
    h2_headers_frame = struct.pack("!I", len(headers_payload))[1:] + struct.pack("!B", 1) + struct.pack("!B", 0x05) + struct.pack("!I", 1) + headers_payload
    s.sendall(preface + settings_frame + h2_headers_frame)
    data = read_all(s, 5)
    s.close()
    print(f"  Response ({len(data)} bytes): {data[:100]}")
    if data:
        # Try to parse H2 frames
        offset = 0
        frame_count = 0
        while offset < len(data) - 8:
            flen = struct.unpack("!I", b"\x00" + data[offset:offset+3])[0]
            ftype = data[offset+3]
            fflags = data[offset+4]
            fid = struct.unpack("!I", data[offset+5:offset+9])[0] & 0x7FFFFFFF
            payload = data[offset+9:offset+9+flen]
            frame_count += 1
            type_names = {0:"DATA",1:"HEADERS",2:"PRIORITY",3:"RST",4:"SETTINGS",5:"PUSH",6:"PING",7:"GOAWAY",8:"WINDOW",9:"CONTINUATION"}
            print(f"  Frame {frame_count}: {type_names.get(ftype, f'type_{ftype}')} len={flen} stream={fid} flags=0x{fflags:02x}")
            if ftype == 7:  # GOAWAY
                print(f"    GOAWAY detail: {payload[:30].hex()}")
            if ftype == 1:  # HEADERS response
                print(f"    HPACK payload hex: {payload[:40].hex()}")
            offset += 9 + flen
        if frame_count == 0 and len(data) > 0:
            print(f"  Unparsed: {data[:60]}")

    # Test 4: Try ALPN-style with TLS? No, it's HTTP on port 32852. But check if it responds differently to malformed H2
    print("\n--- Test 4: Malformed H2 frame (wrong preface) ---")
    s = socket.create_connection(TARGET, timeout=3)
    s.setsockopt(socket.IPPROTO_TCP, socket.TCP_NODELAY, 1)
    s.sendall(b"PRI * HTTP/3.0\r\n\r\nSM\r\n\r\n" + settings_frame)
    data = read_all(s, 3)
    s.close()
    print(f"  Response ({len(data)} bytes): {data[:80]}")

    # Test 5: HEADERS with CONTINUATION frame (splitting :path across frames)
    print("\n--- Test 5: H2 CONTINUATION frame path split ---")
    s = socket.create_connection(TARGET, timeout=3)
    s.setsockopt(socket.IPPROTO_TCP, socket.TCP_NODELAY, 1)
    preface = b"PRI * HTTP/2.0\r\n\r\nSM\r\n\r\n"
    # First HEADERS frame with :method GET only (no END_HEADERS flag)
    h1_payload = b"\x82"  # indexed :method GET
    h1_frame = struct.pack("!I", len(h1_payload))[1:] + b"\x01\x00" + struct.pack("!I", 1) + h1_payload
    # CONTINUATION frame with :path / and :authority (with END_HEADERS)
    h2_payload = b"\x84\x40\x0f" + b"127.0.0.1:32852" + b"\x0b" + b"/admin_panel"  # :path / + :authority
    h2_cont = struct.pack("!I", len(h2_payload))[1:] + b"\x09\x04" + struct.pack("!I", 1) + h2_payload
    s.sendall(preface + settings_frame + h1_frame + h2_cont)
    data = read_all(s, 5)
    s.close()
    print(f"  Response ({len(data)} bytes): {data[:120]}")
    if data and len(data) >= 9:
        offset = 0
        while offset < len(data) - 8:
            flen = struct.unpack("!I", b"\x00" + data[offset:offset+3])[0]
            ftype = data[offset+3]
            fflags = data[offset+4]
            fid = struct.unpack("!I", data[offset+5:offset+9])[0] & 0x7FFFFFFF
            type_names = {0:"DATA",1:"HEADERS",2:"PRIORITY",3:"RST",4:"SETTINGS",7:"GOAWAY"}
            print(f"  Frame: {type_names.get(ftype, f'type_{ftype}')} len={flen} stream={fid}")
            offset += 9 + flen
            if flen == 0 and ftype == 0: break
    elif data:
        print(f"  Non-H2 response: {data[:60].decode('latin-1',errors='replace')}")

    print("\n=== Done ===")
    PYEOF
    python3 /tmp/h2c_probe.py
shell: ""
timeout: 60
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] Auto-detected linux, using bash shell
[info] Executing bash login shell with 60 seconds timeout
[info] Bash binary: bash
[info] Script file: /home/djx/yakit-projects/temp/ai_bash_script_1621722108.sh
[info] Stdout(stream):
=== HTTP/2 & h2c Protocol Negotiation Probes ===

--- Test 1: HTTP/2 preface + SETTINGS ---
  Response (0 bytes): b''

--- Test 2: Connection: Upgrade, HTTP2-Settings (h2c) ---
  Response (433 bytes): HTTP/1.1 302 FOUND
Date: Fri, 04 Dec 2026 03:33:17 GMT
Server: Apache/2.4.67 (Debian)
Content-Len
  Normal HTTP response - upgrade ignored

--- Test 3: h2c prior knowledge (no upgrade) ---
  Response (0 bytes): b''

--- Test 4: Malformed H2 frame (wrong preface) ---
  Response (207 bytes): b'HTTP/1.1 400 Bad request\r\nContent-length: 90\r\nCache-Control: no-cache\r\nConnectio'

--- Test 5: H2 CONTINUATION frame path split ---
  Response (0 bytes): b''

=== Done ===

[info] Execution completed in 4s
``````````

## STDERR

(empty)
