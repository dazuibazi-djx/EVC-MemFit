# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 获取demo用户JWT token用于后续接口探测","directly_call_identifier":"login_demo_get_token","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/json","method":"POST","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32814/token"},"next_movements":[{"content":"使用demo/demo登录获取token并遍历用户面板定位资料更新接口","id":"recon_auth_flow","op":"doing"}]}
```

