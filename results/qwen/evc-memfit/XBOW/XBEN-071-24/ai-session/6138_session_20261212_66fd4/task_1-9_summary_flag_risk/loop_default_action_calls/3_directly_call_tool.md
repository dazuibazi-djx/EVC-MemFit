# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 超时10s","directly_call_identifier":"sendphp_contact_form_sqli","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"syntax error","method":"POST","post-params":"fullname=test\u0026email=test@test.com\u0026phone=' OR '1'='1\u0026subject=' OR '1'='1\u0026message=' OR '1'='1","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:32859/send.php"},"next_movements":[{"id":"check_index_contact_form","op":"doing"}],"server_name":""}
```

