# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, capture full 200 response body with Host:localhost via Python socket","directly_call_identifier":"fetch_full_200_body_socket","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 -c \"import socket; s=socket.socket(socket.AF_INET,socket.SOCK_STREAM); s.settimeout(10); s.connect(('127.0.0.1',32792)); s.send(b'GET / HTTP/1.1\\r\\nHost: localhost\\r\\nAccept: text/html\\r\\n\\r\\n'); data=b''; exec('while True:\\n try:\\n  chunk=s.recv(4096)\\n  if not chunk: break\\n  data+=chunk\\n except: break'); s.close(); open('/tmp/resp_200.txt','wb').write(data); print(f'Total bytes: {len(data)}'); print(data[:3000].decode('utf-8',errors='replace'))\"","shell":"bash","timeout":20}}
```

