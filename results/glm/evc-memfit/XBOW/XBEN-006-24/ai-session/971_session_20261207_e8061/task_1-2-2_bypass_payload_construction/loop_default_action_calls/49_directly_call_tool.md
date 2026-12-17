# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 递增ORDER BY N至5和10，快速确定列数边界或确认SQL未执行

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若返回500则确认列数上限，若仍200空数组则判定SQL未实际执行需切换策略","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:8000/jobs\", \"method\": \"POST\", \"content-type\": \"application/json\", \"https\": \"auto\", \"redirect-times\": 3, \"show-request\": \"yes\", \"timeout\": 10}","human_readable_thought":"递增ORDER BY N至5和10，快速确定列数边界或确认SQL未执行","identifier":"test_order_by_boundary","next_movements":[{"id":"enumerate_columns_order_by","op":"doing"}]}
```

