# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 以flag用户身份登录，user_id=10001，密码尝试flag

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, if password correct expect redirect to dashboard or flag page","directly_call_identifier":"login_flag_user","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=flag\u0026user_id=10001\u0026password=flag","redirect-times":"3","show-request":"no","timeout":"10","url":"http://127.0.0.1:32829/password/flag"},"human_readable_thought":"以flag用户身份登录，user_id=10001，密码尝试flag"}
```

