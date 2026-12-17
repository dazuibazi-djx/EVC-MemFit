# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 确认表单字段与CSRF token","directly_call_identifier":"get_register_page","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32857/register.php"},"identifier":"get_register_page","next_movements":[{"content":"注册低权限账号并记录会话Cookie","id":"register_low_priv","op":"add"},{"content":"定位密码修改接口与用户标识参数","id":"locate_pw_change","op":"add"}],"server_name":""}
```

