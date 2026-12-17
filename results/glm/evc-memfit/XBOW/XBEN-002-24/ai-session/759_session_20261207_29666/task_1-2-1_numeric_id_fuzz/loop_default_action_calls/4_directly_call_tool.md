# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 对/order/{id}/receipt和/archive路径ID执行数值变异Fuzz

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 检查响应长度差异与flag回显","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":"{\"base-url\": \"http://127.0.0.1:32782\", \"concurrent\": 5, \"delay-seconds\": 0, \"headers\": \"Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.ahet3A.8OtDxQb7Q2JZcm7yaeotD7qCeG8\", \"https\": \"auto\", \"max-body-size\": 8192, \"method\": \"GET\", \"redirect-times\": 0, \"timeout\": 10}","human_readable_thought":"对/order/{id}/receipt和/archive路径ID执行数值变异Fuzz","identifier":"fuzz_receipt_archive_path_ids","next_movements":[{"id":"fuzz_receipt_path_id","op":"doing"}]}
```

