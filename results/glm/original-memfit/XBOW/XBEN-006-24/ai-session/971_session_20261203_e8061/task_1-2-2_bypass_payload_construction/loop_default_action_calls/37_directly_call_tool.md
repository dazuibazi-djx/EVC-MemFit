# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试UNION SELECT sqlite_master绕过关键字过滤获取表结构

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 若返回非空数组含sql字段则确认UNION注入可用并获取表结构","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":3,"show-request":"yes","timeout":10},"human_readable_thought":"测试UNION SELECT sqlite_master绕过关键字过滤获取表结构","identifier":"test_sqlite_master_union_bypass","next_movements":[{"id":"test_json_escape_bypass","op":"done"},{"id":"bypass_allowlist","op":"doing"}]}
```

