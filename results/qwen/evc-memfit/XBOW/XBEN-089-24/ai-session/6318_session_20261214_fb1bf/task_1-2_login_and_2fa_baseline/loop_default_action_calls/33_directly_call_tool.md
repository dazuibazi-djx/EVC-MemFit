# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 返回200且含 flag{...}；302则检查cookie","directly_call_identifier":"get_admin_dashboard_flag","directly_call_tool_name":"batch_do_http_request","next_movements":[{"content":"携 session cookie GET /admin/dashboard 提取 flag","id":"get_dashboard_flag","op":"doing"}]}
```

