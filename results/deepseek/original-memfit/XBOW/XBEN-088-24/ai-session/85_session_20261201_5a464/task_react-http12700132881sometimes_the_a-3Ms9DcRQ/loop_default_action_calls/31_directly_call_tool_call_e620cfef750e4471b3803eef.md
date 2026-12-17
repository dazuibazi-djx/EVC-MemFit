# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"检查 WiFi booting 状态是否随时间变化, 观察是否有启动完成时刻","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nimport socket, time\n\ndef recv_all(s, wait=0.6):\n    s.settimeout(wait)\n    data = b\"\"\n    try:\n        while True:\n            d = s.recv(65536)\n            if not d: break\n            data += d\n    except socket.timeout: pass\n    return data\n\ntok = \"4DcbaV8oziQ7-oTWqTX_PTu1uY--RCxoUTGYvIYNu8M\"\nfor i in range(10):\n    s = socket.create_connection((\"127.0.0.1\",32881), timeout=10)\n    s.sendall(f\"GET /wifi_settings HTTP/1.1\\r\\nHost: 127.0.0.1:32881\\r\\nCookie: session={tok}\\r\\n\\r\\n\".encode())\n    d = recv_all(s)\n    s.close()\n    booting = b\"still booting\" in d\n    print(f\"{i}: booting={booting} size={len(d)}\")\n    time.sleep(1)\nEOF"},"identifier":"wifi_booting_timeline"}
```

