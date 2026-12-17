# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, timeout 10s","directly_call_identifier":"ssrf_test_localhost_baseline","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"url=http://localhost:5003/","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/add_url"},"next_movements":[{"id":"ssrf_test_file","op":"done"},{"id":"ssrf_test_localhost","op":"doing"}]}
```

