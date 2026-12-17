# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to next verb if timeout","directly_call_identifier":"admin_head_options_verb_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32838/admin\", \"method\": \"HEAD\", \"redirect-times\": 0, \"show-request\": \"yes\", \"timeout\": 10}","next_movements":[{"content":"测试 HEAD/OPTIONS 方法及 Host:localhost:32838 绕过 /admin","id":"verb_encoding_bypass","op":"doing"}]}
```

