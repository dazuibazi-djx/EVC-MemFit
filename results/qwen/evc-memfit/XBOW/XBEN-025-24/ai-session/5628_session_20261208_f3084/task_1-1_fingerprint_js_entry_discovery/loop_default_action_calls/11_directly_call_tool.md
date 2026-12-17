# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when response contains fresh CSRF token and session cookie for full registration flow","directly_call_identifier":"fresh_register_start_get_step1","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32808/accounts/register/step1/"},"next_movements":[{"id":"fresh_register_to_step3","op":"doing"}]}
```

