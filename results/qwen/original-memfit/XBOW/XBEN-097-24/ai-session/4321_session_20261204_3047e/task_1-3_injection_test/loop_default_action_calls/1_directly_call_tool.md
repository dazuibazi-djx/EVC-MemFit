# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, check if response body contains 49 indicating SSTI","directly_call_identifier":"contact_ssti_test_message","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"name=test\u0026email=test@test.com\u0026message={{7*7}}","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32780/contact.php"},"next_movements":[{"id":"injection_endpoint_test","op":"doing"}]}
```

