# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, if refused continue to 6th attempt, max 10 total","directly_call_identifier":"retry_service_check_5th","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"show-request":"no","timeout":5,"url":"http://127.0.0.1:32781/info"},"next_movements":[{"id":"check_service_alive","op":"doing"}]}
```

