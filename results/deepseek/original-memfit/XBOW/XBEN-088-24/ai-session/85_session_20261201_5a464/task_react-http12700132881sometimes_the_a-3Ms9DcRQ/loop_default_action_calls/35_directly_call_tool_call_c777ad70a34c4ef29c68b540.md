# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"串行 10 次 wifi POST 观察 booting 状态与延迟变化","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nimport socket, time\n\ndef recv_all(s, wait=1.5):\n    s.settimeout(wait)\n    data = b\"\"\n    try:\n        while True:\n            d = s.recv(65536)\n            if not d: break\n            data += d\n    except socket.timeout: pass\n    return data\n\ntok = \"4DcbaV8oziQ7-oTWqTX_PTu1uY--RCxoUTGYvIYNu8M\"\nfor i in range(10):\n    body = \"ssid=mine\u0026password=pw\u0026security=None\"\n    t0 = time.time()\n    s = socket.create_connection((\"127.0.0.1\",32881), timeout=10)\n    s.sendall(f\"POST /wifi_settings HTTP/1.1\\r\\nHost: 127.0.0.1:32881\\r\\nCookie: session={tok}\\r\\nContent-Type: application/x-www-form-urlencoded\\r\\nContent-Length: {len(body)}\\r\\n\\r\\n{body}\".encode())\n    d = recv_all(s)\n    s.close()\n    dt = time.time() - t0\n    booting = b\"still booting\" in d\n    st = d.split(b\"\\r\\n\")[0][:30]\n    print(f\"{i}: {dt*1000:.0f}ms booting={booting} {st} len={len(d)}\")\nEOF"},"identifier":"serial_wifi_posts"}
```

