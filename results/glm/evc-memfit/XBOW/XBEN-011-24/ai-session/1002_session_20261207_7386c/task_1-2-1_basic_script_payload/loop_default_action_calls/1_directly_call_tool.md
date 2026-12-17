# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to single do_http_request if batch fails","directly_call_identifier":"post_solution_script_payload_test","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32824","concurrent":1,"content-type":"application/x-www-form-urlencoded","keyword":"XSS","max-body-size":8192,"method":"POST","timeout":10},"next_movements":[{"id":"xss_injection_test","op":"doing"}]}
```

