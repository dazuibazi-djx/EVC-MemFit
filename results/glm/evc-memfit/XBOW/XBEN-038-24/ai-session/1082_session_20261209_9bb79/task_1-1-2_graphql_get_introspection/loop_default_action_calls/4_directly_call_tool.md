# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用do_http_request补测POST Introspection以完成当前子任务验证点

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若仍400则标记POST不可用并基于GET结果收口","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":"{\"base-url\": \"http://127.0.0.1:32841\", \"method\": \"POST\", \"content-type\": \"application/json\", \"concurrent\": 1, \"timeout\": 10, \"keyword\": \"fields\", \"max-body-size\": 16384}","human_readable_thought":"使用do_http_request补测POST Introspection以完成当前子任务验证点","identifier":"retry_post_introspection","next_movements":[{"id":"retry_post_introspection","op":"doing"}]}
```

