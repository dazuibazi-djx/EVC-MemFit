# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 302 with fresh session cookie","directly_call_identifier":"relogin_user_user","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=user\u0026password=user","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:5003/login"},"next_movements":[{"content":"重新登录获取新鲜会话 cookie 后，对 /remind?date 发送 {{7*7}} 模板 payload 检查求值结果","id":"ssti_remind_date_77","op":"doing"}]}
```

