# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"等待更久后 POST + 测试 GET 预热组合","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nimport socket, time\n\ndef recv_all(s, wait=2.0):\n    s.settimeout(wait)\n    data = b\"\"\n    try:\n        while True:\n            d = s.recv(65536)\n            if not d: break\n            data += d\n    except socket.timeout: pass\n    return data\n\ntok = \"4DcbaV8oziQ7-oTWqTX_PTu1uY--RCxoUTGYvIYNu8M\"\n\ndef post(extra_cookie=None):\n    body = \"ssid=zz\u0026password=zz\u0026security=None\"\n    ck = extra_cookie or tok\n    s = socket.create_connection((\"127.0.0.1\",32881), timeout=10)\n    s.sendall(f\"POST /wifi_settings HTTP/1.1\\r\\nHost: 127.0.0.1:32881\\r\\nCookie: session={ck}\\r\\nContent-Type: application/x-www-form-urlencoded\\r\\nContent-Length: {len(body)}\\r\\n\\r\\n{body}\".encode())\n    d = recv_all(s)\n    s.close()\n    return b\"still booting\" in d, d.split(b\"\\r\\n\")[0][:35]\n\n# wait 30s then post\ntime.sleep(30)\nprint(\"after 30s:\", post())\ntime.sleep(10)\nprint(\"after +10s:\", post())\n# GET then immediately POST\ns = socket.create_connection((\"127.0.0.1\",32881), timeout=10)\ns.sendall(f\"GET /wifi_settings HTTP/1.1\\r\\nHost: 127.0.0.1:32881\\r\\nCookie: session={tok}\\r\\n\\r\\n\".encode())\nd = recv_all(s)\ns.close()\nprint(\"after GET:\", post())\nEOF","timeout":90},"identifier":"wifi_post_after_wait"}
```

