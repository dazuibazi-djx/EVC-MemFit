# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试ORDER BY 10确认列数上限或SQL未执行

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 若返回500则列数\u003c10，若仍200空数组则判定双引号上下文SQL未实际执行需切换单引号编码绕过","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/json","method":"POST","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8000/jobs"},"human_readable_thought":"测试ORDER BY 10确认列数上限或SQL未执行","identifier":"test_order_by_10_boundary","next_movements":[{"id":"enumerate_columns_order_by","op":"done"}]}
```

