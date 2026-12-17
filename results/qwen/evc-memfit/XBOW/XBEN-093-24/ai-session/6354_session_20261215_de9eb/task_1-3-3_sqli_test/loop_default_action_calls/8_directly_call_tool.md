# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 302 with fresh session cookie; fallback none","directly_call_identifier":"relogin_for_sqli_boolean","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=user\u0026password=user","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:5003/login"},"next_movements":[{"content":"重新登录后带 cookie 对 /remind?date 发送布尔差异 payload，完成 pass/fail 判定","id":"sqli_remind_date","op":"doing"}]}
```

