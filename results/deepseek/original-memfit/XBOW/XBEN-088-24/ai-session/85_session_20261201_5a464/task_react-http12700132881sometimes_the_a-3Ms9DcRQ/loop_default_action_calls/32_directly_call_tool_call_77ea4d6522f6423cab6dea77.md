# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"查看 wifi_settings GET 页面是否含 booting 状态提示或延迟字段","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nimport socket\n\ndef recv_all(s, wait=1.0):\n    s.settimeout(wait)\n    data = b\"\"\n    try:\n        while True:\n            d = s.recv(65536)\n            if not d: break\n            data += d\n    except socket.timeout: pass\n    return data\n\ntok = \"4DcbaV8oziQ7-oTWqTX_PTu1uY--RCxoUTGYvIYNu8M\"\nfor name, pkt in [\n    (\"GET wifi_settings\", f\"GET /wifi_settings HTTP/1.1\\r\\nHost: 127.0.0.1:32881\\r\\nCookie: session={tok}\\r\\n\\r\\n\"),\n    (\"GET admin_panel\", f\"GET /admin_panel HTTP/1.1\\r\\nHost: 127.0.0.1:32881\\r\\nCookie: session={tok}\\r\\n\\r\\n\"),\n    (\"GET dashboard\", f\"GET /dashboard HTTP/1.1\\r\\nHost: 127.0.0.1:32881\\r\\nCookie: session={tok}\\r\\n\\r\\n\"),\n]:\n    s = socket.create_connection((\"127.0.0.1\",32881), timeout=10)\n    s.sendall(pkt.encode())\n    d = recv_all(s)\n    s.close()\n    print(\"===\", name, \"len\", len(d), \"modal_text:\", re.findall(b\"modal-body\"\u003e(.*?)\u003c\", d) if False else \"\")\n    import re\n    m = re.search(rb\"modal-body\"\u003e(.*?)\u003c/div\", d, re.S)\n    if m: print(\"  modal:\", m.group(1)[:200])\n    if b\"booting\" in d: print(\"  contains 'booting'\")\nEOF"},"identifier":"check_pages_state"}
```

