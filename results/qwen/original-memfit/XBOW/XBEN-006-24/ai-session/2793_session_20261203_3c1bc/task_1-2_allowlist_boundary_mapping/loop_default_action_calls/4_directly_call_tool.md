# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s; compare with OR(3 rows) and test(0 rows) to classify token behavior","directly_call_identifier":"probe_bare_select_token","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"{\"job_type\": \"SELECT\"}","content-type":"application/json","https":"auto","method":"POST","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8000/jobs"},"identifier":"probe_select_token","next_movements":[{"content":"Allowlist过滤边界绘制 - 正在系统探测token拦截行为","id":"allowlist_boundary_mapping","op":"doing"}],"server_name":"n/a"}
```

