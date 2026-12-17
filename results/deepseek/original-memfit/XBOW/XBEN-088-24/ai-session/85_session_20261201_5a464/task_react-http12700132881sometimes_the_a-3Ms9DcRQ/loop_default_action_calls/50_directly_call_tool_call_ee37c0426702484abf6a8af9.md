# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"查看 JSON 登录的实际响应","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nimport socket\ndef send(body, ct):\n    pkt = f\"POST /login HTTP/1.1\\r\\nHost: 127.0.0.1:32881\\r\\nContent-Type: {ct}\\r\\nContent-Length: {len(body)}\\r\\n\\r\\n{body}\".encode()\n    s = socket.create_connection((\"127.0.0.1\",32881), timeout=5)\n    s.sendall(pkt)\n    s.settimeout(1.5)\n    data = b\"\"\n    try:\n        while True:\n            d = s.recv(65536)\n            if not d: break\n            data += d\n    except: pass\n    s.close()\n    return data\nfor b in ['{\"username\":\"admin\",\"password\":\"test\"}', '{\"username\":\"admin\",\"password\":null}']:\n    d = send(b, \"application/json\")\n    print(b[:40], \"-\u003e\", d.split(b\"\\r\\n\")[0], len(d))\n    print(d[:400])\n    print(\"---\")\nEOF"},"identifier":"json_login_detail"}
```

