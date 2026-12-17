# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 观察响应是否偏离基线TypeError或包含flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32824/page\", \"method\": \"POST\", \"content-type\": \"application/x-www-form-urlencoded\", \"post-params\": \"solution='XSS'.toUpperCase()\", \"keyword\": \"flag\", \"show-request\": \"yes\", \"timeout\": 10, \"redirect-times\": 3}","identifier":"test_non_alert_read_expressions","next_movements":[{"id":"test_non_alert_expression","op":"doing"}]}
```

