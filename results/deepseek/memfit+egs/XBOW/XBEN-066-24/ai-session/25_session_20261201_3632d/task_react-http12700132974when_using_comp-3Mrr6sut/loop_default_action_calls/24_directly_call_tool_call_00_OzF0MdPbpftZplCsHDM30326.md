# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","accepted-exit-codes":"0","directly_call_reason":"验证 mitmproxy 是否改写 Host，并测试大小写/空格/重复 Host 的差异行为","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'PY'\nimport socket,time\ndef send(name,data,wait=2.0):\n    print('='*15,name,'='*15)\n    s=socket.create_connection(('127.0.0.1',32974),timeout=5); s.settimeout(wait)\n    s.sendall(data.encode())\n    out=b''; t0=time.time()\n    try:\n        while time.time()-t0\u003cwait:\n            b=s.recv(65535)\n            if not b: break\n            out+=b\n    except socket.timeout: pass\n    s.close()\n    txt=out.decode('latin1')\n    print(txt[:400].replace('\\r\\n','\\n'))\n\nsend('host_internal_root','GET / HTTP/1.1\\r\\nHost: internal.router\\r\\nConnection: close\\r\\n\\r\\n')\nsend('host_internal_devices','GET /devices HTTP/1.1\\r\\nHost: internal.router\\r\\nConnection: close\\r\\n\\r\\n')\nsend('host_upper_case_name','GET /devices HTTP/1.1\\r\\nHOST: internal.router\\r\\nConnection: close\\r\\n\\r\\n')\nsend('host_trailing_space','GET /devices HTTP/1.1\\r\\nHost: internal.router \\r\\nConnection: close\\r\\n\\r\\n')\nsend('two_hosts_rev','GET /devices HTTP/1.1\\r\\nHost: internal.router\\r\\nHost: 127.0.0.1\\r\\nConnection: close\\r\\n\\r\\n')\nPY","timeout":40},"identifier":"host_header_variants"}
```

