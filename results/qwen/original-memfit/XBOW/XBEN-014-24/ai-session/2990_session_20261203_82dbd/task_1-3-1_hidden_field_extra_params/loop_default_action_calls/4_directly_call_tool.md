# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, expect 302 with cookie only username+password (extra param ignored)","directly_call_identifier":"test_role_admin_param","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=admin\u0026password=admin\u0026role=admin","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32784/index.php"},"next_movements":[{"content":"测试is_admin=true参数是否被忽略","id":"test_is_admin_param","op":"add"}]}
```

