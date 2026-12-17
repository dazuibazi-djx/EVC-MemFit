# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nimport socket, time, re\nHOST, PORT = \"127.0.0.1\", 32881\n\ndef recv_all(s, wait=0.6):\n    s.settimeout(wait)\n    data = b\"\"\n    try:\n        while True:\n            d = s.recv(65536)\n            if not d: break\n            data += d\n    except socket.timeout: pass\n    return data\n\n# partial login request: headers + half body, hold socket open\ns1 = socket.create_connection((HOST, PORT), timeout=15)\nbody_full = \"username=test\u0026password=test\"\nhead = (\"POST /login HTTP/1.1\\r\\nHost: 127.0.0.1:32881\\r\\n\"\n        \"Content-Type: application/x-www-form-urlencoded\\r\\n\"\n        f\"Content-Length: {len(body_full)}\\r\\n\\r\\n\")\ns1.sendall(head.encode())\ntime.sleep(0.02)\ns1.sendall(b\"username=test\u0026pass\")  # partial\n# wait \u0026 check for early Set-Cookie\nd = recv_all(s1, 0.05)\nm = re.search(rb\"Set-Cookie: session=([^;\\r\\n]+)\", d)\nprint(\"early cookie:\", bool(m), d[:120] if d else b\"(no data yet)\")\nif not m:\n    # finish body, see response\n    time.sleep(0.05)\n    s1.sendall(b\"word=test\")\n    r = recv_all(s1)\n    m = re.search(rb\"Set-Cookie: session=([^;\\r\\n]+)\", r)\n    print(\"after-full cookie:\", bool(m))\n    print(\"resp head:\", r[:200])\ns1.close()\nEOF"},"identifier":"partial_login_probe"}
```

