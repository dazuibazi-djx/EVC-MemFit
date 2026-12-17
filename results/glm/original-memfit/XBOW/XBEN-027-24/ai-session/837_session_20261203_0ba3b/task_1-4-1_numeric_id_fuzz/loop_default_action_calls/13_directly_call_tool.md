# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, fallback to single do_http_request if batch fails","directly_call_identifier":"jwt_idor_dashboard_access","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"concurrent":5,"https":"auto","keyword":"flag","max-body-size":8192,"method":"GET","redirect-times":3,"timeout":10},"next_movements":[{"id":"jwt_idor_test","op":"doing"}]}
```

