# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, fallback to error analysis if timeout","directly_call_identifier":"sqli_baseline_jobs","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/json","method":"POST","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8000/jobs"},"next_movements":[{"id":"identify_injection_point","op":"doing"}]}
```

