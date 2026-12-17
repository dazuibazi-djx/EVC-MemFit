# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"wifi_settings POST 提交与 admin_panel POST 探测","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nimport socket\n\ndef req(method, path, cookie=None, body=None):\n    s = socket.create_connection((\"127.0.0.1\",32881), timeout=10)\n    h = f\"{method} {path} HTTP/1.1\\r\\nHost: 127.0.0.1:32881\\r\\n\"\n    if cookie: h += f\"Cookie: session={cookie}\\r\\n\"\n    h += \"Connection: close\\r\\n\"\n    if body:\n        h += f\"Content-Type: application/x-www-form-urlencoded\\r\\nContent-Length: {len(body)}\\r\\n\"\n    h += \"\\r\\n\"\n    if body: h += body\n    s.sendall(h.encode())\n    s.settimeout(3)\n    data = b\"\"\n    try:\n        while True:\n            d = s.recv(65536)\n            if not d: break\n            data += d\n    except: pass\n    s.close()\n    return data\n\ntok = \"4DcbaV8oziQ7-oTWqTX_PTu1uY--RCxoUTGYvIYNu8M\"\ntests = [\n    (\"POST\", \"/wifi_settings\", \"ssid=test\u0026password=abc\u0026security=None\"),\n    (\"POST\", \"/admin_panel\", \"debug=session\"),\n    (\"POST\", \"/admin_panel\", \"\"),\n    (\"GET\", \"/admin_panel?debug=session\", None),\n    (\"GET\", \"/logout?debug=session\", tok),\n]\nfor m, p, b in tests:\n    r = req(m, p, cookie=tok, body=b)\n    status = r.split(b\"\\r\\n\")[0]\n    body_part = r.split(b\"\\r\\n\\r\\n\",1)[-1]\n    has_modal = b\"errorModal\" in body_part\n    has_flag = b\"flag\" in body_part.lower()\n    print(m, p, repr(b)[:30], status[:40], len(body_part), \"modal\" if has_modal else \"no-modal\", \"FLAG\" if has_flag else \"\")\nEOF"},"identifier":"post_endpoints_probe"}
```

