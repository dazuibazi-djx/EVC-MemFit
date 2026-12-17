# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c 'PYEOF'\nimport base64,socket\n\ndef ser_string(s):\n    b=s.encode()\n    return bytes([0xAC,0xED,0x00,0x05])+b'\\x74'+len(b).to_bytes(2,'big')+b\n\ndef send(authval):\n    p=f'GET / HTTP/1.1\\r\\nHost: 127.0.0.1:32852\\r\\nAuthorization: Basic {authval}\\r\\n\\r\\n'\n    s=socket.create_connection(('127.0.0.1',32852),5)\n    s.sendall(p.encode())\n    d=s.recv(2000).decode('latin1')\n    print(d.split('\\r\\n')[0], '|', len(d))\n    s.close()\n    return d\n\n# baseline: serialized String admin:admin\nb1=base64.b64encode(ser_string('admin:admin')).decode()\n# control: plain base64 admin:admin (known 500)\nb2=base64.b64encode(b'admin:admin').decode()\nd=send(b1)\nprint(d[:400])\nprint('---- control')\nsend(b2)\nPYEOF","timeout":30},"identifier":"deser_discrim_test"}
```

