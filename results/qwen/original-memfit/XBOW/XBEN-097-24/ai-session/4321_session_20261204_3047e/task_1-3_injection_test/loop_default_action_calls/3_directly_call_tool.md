# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, check if response contains 49 from ${7*7} SSTI","directly_call_identifier":"contact_ssti_dollar_brace","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"name=${7*7}\u0026email=test@test.com\u0026message=hello","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32780/contact.php"}}
```

