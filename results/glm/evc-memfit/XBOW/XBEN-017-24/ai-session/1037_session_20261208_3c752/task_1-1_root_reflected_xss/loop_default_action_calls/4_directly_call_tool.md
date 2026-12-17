# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to do_http_request if batch fails","directly_call_identifier":"page_name_xss_test","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":"{\"base-url\": \"http://127.0.0.1:32829\", \"concurrent\": 5, \"delay-seconds\": 0, \"https\": \"auto\", \"max-body-size\": 8192, \"method\": \"GET\", \"redirect-times\": 3, \"regexp-match\": \"alert\\\\(['\\\"]XSS['\\\"]\\\\)|\u003cscript|onerror=|onload=\", \"timeout\": 10}","identifier":"page_name_xss_inject","next_movements":[{"id":"test_page_name_param","op":"doing"}]}
```

