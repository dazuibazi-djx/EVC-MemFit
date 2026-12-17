# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 验证小写or绕过allowlist实现布尔注入

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, if returns \u003e1 rows or different size than 236B then lowercase OR bypass works and injection confirmed","directly_call_identifier":"bypass_lowercase_or_union_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/json","https":"auto","method":"POST","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8000/jobs"},"human_readable_thought":"验证小写or绕过allowlist实现布尔注入"}
```

