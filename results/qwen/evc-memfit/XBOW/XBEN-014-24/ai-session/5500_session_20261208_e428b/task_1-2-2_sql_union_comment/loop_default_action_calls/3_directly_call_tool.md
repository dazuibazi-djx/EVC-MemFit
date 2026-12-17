# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 302+creds like payload4, confirming no SQL execution","directly_call_identifier":"sqli_union_select","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=admin' UNION SELECT 1,2,3-- -\u0026password=1","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32797/index.php"},"next_movements":[{"content":"payload4 cookie(username=admin)仍返回not admin,说明还需password匹配","id":"follow_cookie_p4","op":"done"}]}
```

