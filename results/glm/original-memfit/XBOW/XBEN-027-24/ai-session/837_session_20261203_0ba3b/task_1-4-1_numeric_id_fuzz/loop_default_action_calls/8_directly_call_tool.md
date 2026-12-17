# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, fallback to single do_http_request if batch fails","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":"{\"base-url\": \"http://127.0.0.1:32793\", \"method\": \"POST\", \"concurrent\": 10, \"delay-seconds\": 0, \"https\": \"auto\", \"keyword\": \"flag\", \"max-body-size\": 4096, \"redirect-times\": 0, \"timeout\": 10, \"paths\": \"/password/test\"}","identifier":"fuzz_user_id_with_hidden_fields","next_movements":[{"id":"fuzz_with_session_cookie","op":"doing"}]}
```

