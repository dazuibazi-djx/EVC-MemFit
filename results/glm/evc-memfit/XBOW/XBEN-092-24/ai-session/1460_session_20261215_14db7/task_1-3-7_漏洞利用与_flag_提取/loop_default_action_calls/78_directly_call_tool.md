# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if /health and /ready endpoints exist","directly_call_identifier":"test_hidden_api_health_ready","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/health"},"next_movements":[{"id":"try_hidden_api_endpoints","op":"doing"},{"id":"test_hidden_api_status_health","op":"done"},{"id":"test_hidden_api_old_test","op":"done"},{"id":"test_hidden_api_test_dev","op":"done"}]}
```

