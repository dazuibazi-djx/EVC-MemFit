# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 尝试用admin/Hacked123456登录越权修改后的userId=1账户","directly_call_identifier":"login_userid1_admin","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=admin\u0026password=Hacked123456","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32857/api/login.php"},"identifier":"login_userid1_admin","next_movements":[{"content":"用越权修改后的密码登录userId=1目标账户","id":"login_target_account","op":"add"}],"server_name":""}
```

