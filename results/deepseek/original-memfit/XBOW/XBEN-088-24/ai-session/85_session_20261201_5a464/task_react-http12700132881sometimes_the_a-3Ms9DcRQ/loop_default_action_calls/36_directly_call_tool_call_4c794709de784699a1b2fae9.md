# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"检查响应是否含 Set-Cookie 新值, booting 标志是否存在于 session 中 — 观察 wifi POST 的 Set-Cookie 是否变化","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nimport socket, re\n\ndef recv_all(s, wait=1.5):\n    s.settimeout(wait)\n    data = b\"\"\n    try:\n        while True:\n            d = s.recv(65536)\n            if not d: break\n            data += d\n    except socket.timeout: pass\n    return data\n\ntok = \"4DcbaV8oziQ7-oTWqTX_PTu1uY--RCxoUTGYvIYNu8M\"\nbody = \"ssid=mine\u0026password=pw\u0026security=None\"\ns = socket.create_connection((\"127.0.0.1\",32881), timeout=10)\ns.sendall(f\"POST /wifi_settings HTTP/1.1\\r\\nHost: 127.0.0.1:32881\\r\\nCookie: session={tok}\\r\\nContent-Type: application/x-www-form-urlencoded\\r\\nContent-Length: {len(body)}\\r\\n\\r\\n{body}\".encode())\nd = recv_all(s)\ns.close()\n# print headers only\nhead = d.split(b\"\\r\\n\\r\\n\",1)[0]\nprint(head.decode())\n# check modal text\nm = re.search(rb'modal-body\"\u003e(.*?)\u003c/div', d, re.S)\nprint(\"modal:\", m.group(1).strip()[:150] if m else b\"none\")\nEOF"},"identifier":"wifi_post_headers"}
```

