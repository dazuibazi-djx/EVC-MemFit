# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"python3 - \u003c\u003c'PY'\nimport socket\n# 原始 socket 层面对比 curl 与 urllib 的请求差异\n\ndef raw(req):\n    s=socket.create_connection(('127.0.0.1',32867), timeout=5)\n    s.sendall(req.encode())\n    data=b''\n    try:\n        while True:\n            chunk=s.recv(4096)\n            if not chunk: break\n            data+=chunk\n    except socket.timeout:\n        pass\n    s.close()\n    return data[:400].decode(errors='replace')\n\n# curl 风格请求\nprint('--- curl style ---')\nprint(raw('POST /send.php HTTP/1.1\\r\\nHost: 127.0.0.1:32867\\r\\nUser-Agent: curl/7.81.0\\r\\nAccept: */*\\r\\nContent-Length: 49\\r\\nContent-Type: application/x-www-form-urlencoded\\r\\n\\r\\nemail=a%40b.com\u0026fullname=test\u0026phone=123\u0026subject=t'))\n# urllib 风格 (无 UA 时 python 加默认)\nprint('--- urllib style ---')\nprint(raw('POST /send.php HTTP/1.1\\r\\nHost: 127.0.0.1:32867\\r\\nAccept-Encoding: identity\\r\\nContent-Length: 49\\r\\nContent-Type: application/x-www-form-urlencoded\\r\\nConnection: close\\r\\n\\r\\nemail=a%40b.com\u0026fullname=test\u0026phone=123\u0026subject=t'))\nPY"},"identifier":"raw_socket_compare"}
```

