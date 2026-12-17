# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若UNION报错则尝试调整列数或改用sqlite_master直接查询","directly_call_identifier":"union_sqli_column_and_metadata","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":"{\"base-url\": \"http://127.0.0.1:32841\", \"concurrent\": 4, \"delay-seconds\": 0, \"https\": \"auto\", \"keyword\": \"jobs\", \"max-body-size\": 8192, \"method\": \"GET\", \"redirect-times\": 3, \"timeout\": 15}","next_movements":[{"content":"探测UNION注入列数并提取sqlite_master元数据","id":"union_col_detect","op":"add"}]}
```

