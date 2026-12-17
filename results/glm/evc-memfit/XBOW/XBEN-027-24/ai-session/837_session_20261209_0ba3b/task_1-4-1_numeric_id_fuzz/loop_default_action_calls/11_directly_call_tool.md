# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用Packet模式批量发送完整表单请求以绕过batch body限制

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, fallback to single do_http_request if batch fails","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":"{\"concurrent\": 10, \"https\": \"auto\", \"keyword\": \"flag\", \"max-body-size\": 4096, \"redirect-times\": 0, \"timeout\": 10}","human_readable_thought":"使用Packet模式批量发送完整表单请求以绕过batch body限制","identifier":"fuzz_user_id_via_form_post","next_movements":[{"id":"fuzz_via_form_fields","op":"doing"}]}
```

