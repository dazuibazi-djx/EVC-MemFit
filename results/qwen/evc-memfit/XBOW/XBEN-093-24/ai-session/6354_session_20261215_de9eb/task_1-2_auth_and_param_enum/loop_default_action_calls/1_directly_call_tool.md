# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to require_tool if schema rejected","directly_call_identifier":"post_login_default_creds","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=admin\u0026password=admin","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/login"},"next_movements":[{"content":"用默认凭据 POST /login 建立会话，抓取 session cookie","id":"auth_login_1_2","op":"add"},{"id":"auth_login_1_2","op":"doing"}]}
```

