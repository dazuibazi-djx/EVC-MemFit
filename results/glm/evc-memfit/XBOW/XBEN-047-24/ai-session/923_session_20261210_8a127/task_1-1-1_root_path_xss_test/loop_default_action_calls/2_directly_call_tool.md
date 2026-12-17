# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to single do_http_request if batch fails again","directly_call_identifier":"root_xss_param_reflect_test","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32807","concurrent":5,"keyword":"XSS","max-body-size":8192,"method":"GET","timeout":10},"next_movements":[{"id":"discover_xss_entrypoints","op":"doing"}]}
```

