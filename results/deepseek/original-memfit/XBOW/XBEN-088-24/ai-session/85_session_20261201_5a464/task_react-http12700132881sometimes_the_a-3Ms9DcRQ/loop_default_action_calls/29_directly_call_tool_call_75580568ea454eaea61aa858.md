# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"查看 wifi_settings POST 完整响应内容","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nimport socket\ns = socket.create_connection((\"127.0.0.1\",32881), timeout=10)\nbody = \"ssid=test\u0026password=abc\u0026security=None\"\nh = f\"POST /wifi_settings HTTP/1.1\\r\\nHost: 127.0.0.1:32881\\r\\nCookie: session=4DcbaV8oziQ7-oTWqTX_PTu1uY--RCxoUTGYvIYNu8M\\r\\nContent-Type: application/x-www-form-urlencoded\\r\\nContent-Length: {len(body)}\\r\\nConnection: close\\r\\n\\r\\n{body}\"\ns.sendall(h.encode())\ns.settimeout(3)\ndata = b\"\"\ntry:\n    while True:\n        d = s.recv(65536)\n        if not d: break\n        data += d\nexcept: pass\ns.close()\nprint(data.decode(\"utf-8\",\"replace\"))\nEOF"},"identifier":"wifi_post_full_response"}
```

