# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用ORDER BY枚举列数确认查询结构

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 若返回500则确认列数超出当前N值","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/json","method":"POST","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8000/jobs"},"human_readable_thought":"使用ORDER BY枚举列数确认查询结构","identifier":"order_by_column_enum","next_movements":[{"id":"enumerate_columns_order_by","op":"doing"}]}
```

