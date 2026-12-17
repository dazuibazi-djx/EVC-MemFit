# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"baseline_admin","params":{"timeout":10,"url":"http://127.0.0.1:5003/admin"},"reason":"未认证访问 /admin 基线","tool_name":"do_http_request"},{"identifier":"baseline_flag","params":{"timeout":10,"url":"http://127.0.0.1:5003/flag"},"reason":"未认证访问 /flag 基线","tool_name":"do_http_request"},{"identifier":"baseline_dashboard","params":{"timeout":10,"url":"http://127.0.0.1:5003/dashboard"},"reason":"未认证访问 /dashboard 基线","tool_name":"do_http_request"},{"identifier":"baseline_logout","params":{"timeout":10,"url":"http://127.0.0.1:5003/logout"},"reason":"未认证访问 /logout 基线","tool_name":"do_http_request"}],"identifier":"baseline_protected_paths"}
```

