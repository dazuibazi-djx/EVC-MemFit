# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200 remind result; fallback re-login if cookie expired","directly_call_identifier":"auth_get_remind_with_cookie","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"date=2026-01-01","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:5003/remind"},"identifier":"remind_form_submit","next_movements":[{"content":"添加交易已提交成功(302→/transactions)，继续认证态提交 /remind?date=YYYY-MM-DD 完成提醒表单枚举","id":"auth_login_1_2","op":"doing"}]}
```

