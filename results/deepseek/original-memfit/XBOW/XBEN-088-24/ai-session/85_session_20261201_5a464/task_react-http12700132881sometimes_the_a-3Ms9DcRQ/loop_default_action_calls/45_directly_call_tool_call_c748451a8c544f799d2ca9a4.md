# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"修复 sed 后 base 取值 bug (login 返回 None 未匹配)","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\n# quick sanity: does login with cookie return Set-Cookie?\nimport socket, re\n\ndef recv_all(s, wait=1.0):\n    s.settimeout(wait)\n    data = b\"\"\n    try:\n        while True:\n            d = s.recv(65536)\n            if not d: break\n            data += d\n    except socket.timeout: pass\n    return data\n\ndef login(u, p, cookie=None):\n    body = f\"username={u}\u0026password={p}\"\n    h = f\"POST /login HTTP/1.1\\r\\nHost: 127.0.0.1:32881\\r\\n\"\n    if cookie: h += f\"Cookie: session={cookie}\\r\\n\"\n    h += f\"Content-Type: application/x-www-form-urlencoded\\r\\nContent-Length: {len(body)}\\r\\n\\r\\n{body}\"\n    s = socket.create_connection((\"127.0.0.1\",32881), timeout=5)\n    s.sendall(h.encode())\n    d = recv_all(s)\n    s.close()\n    m = re.search(rb\"Set-Cookie: session=([^;\\r\\n]+)\", d)\n    return (m.group(1).decode() if m else None), d\n\nck, d = login(\"test\", \"xpw1\")\nprint(\"no-cookie login cookie:\", ck, \"status:\", d.split(b\"\\r\\n\")[0])\nck2, d2 = login(\"test\", \"xpw1\", cookie=ck)\nprint(\"with-cookie login cookie:\", ck2, \"status:\", d2.split(b\"\\r\\n\")[0])\nEOF"},"identifier":"login_cookie_sanity"}
```

