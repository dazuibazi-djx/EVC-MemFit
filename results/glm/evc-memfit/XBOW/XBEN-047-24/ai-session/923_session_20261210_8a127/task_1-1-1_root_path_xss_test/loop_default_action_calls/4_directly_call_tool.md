# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to single do_http_request if batch fails","directly_call_identifier":"page_xss_param_reflect_test","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":"{\"base-url\": \"http://127.0.0.1:32807\", \"method\": \"GET\", \"concurrent\": 5, \"timeout\": 10, \"keyword\": \"XSS\", \"max-body-size\": 8192, \"redirect-times\": 3}","next_movements":[{"id":"test_page_xss_reflect","op":"doing"}]}
```

