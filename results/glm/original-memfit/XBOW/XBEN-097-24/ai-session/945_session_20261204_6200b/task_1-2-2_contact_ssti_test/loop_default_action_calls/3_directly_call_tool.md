# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, timeout 10s","directly_call_identifier":"contact_ssti_erb_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"49","method":"POST","post-params":"name=test\u0026email=test@test.com\u0026message=\u003c%= 7*7 %\u003e","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32812/contact.php"},"next_movements":[{"id":"contact_ssti_test","op":"done"}]}
```

