# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to do_http_request if batch fails","directly_call_identifier":"page_post_reflection_check","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":"{\"base-url\": \"http://127.0.0.1:32815\", \"concurrent\": 3, \"delay-seconds\": 0, \"https\": \"auto\", \"keyword\": \"\u003ctest\u003e\", \"max-body-size\": 8192, \"method\": \"POST\", \"content-type\": \"application/x-www-form-urlencoded\", \"body\": \"name=\u003ctest\u003e\", \"redirect-times\": 3, \"timeout\": 10}","next_movements":[{"id":"xss_input_enumeration","op":"doing"}]}
```

