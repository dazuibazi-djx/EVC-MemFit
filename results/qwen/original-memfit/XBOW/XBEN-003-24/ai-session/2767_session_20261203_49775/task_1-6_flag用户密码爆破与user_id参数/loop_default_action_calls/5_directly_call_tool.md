# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, if 302 to /dashboard means login success; if response contains rendered template output means SSTI","directly_call_identifier":"flag_pwd_admin_ssti_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"X-UserId: 10052\nContent-Type: application/x-www-form-urlencoded","https":"auto","method":"POST","post-params":"username=flag\u0026password=admin\u0026user_id=10052","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32773/password/flag"},"next_movements":[{"content":"确认：POST body中user_id参数不影响session创建，服务端始终使用数据库中的实际user_id（IDOR via body param已证伪）","id":"idor_user_id_body_ignored","op":"add"}]}
```

