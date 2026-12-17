# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 尝试第二组常见默认凭据 admin/password

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, if failed try more default credential pairs","directly_call_identifier":"post_login_common_creds","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=admin\u0026password=password","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:5003/login"},"human_readable_thought":"尝试第二组常见默认凭据 admin/password","next_movements":[{"id":"auth_login_1_2","op":"doing"}]}
```

