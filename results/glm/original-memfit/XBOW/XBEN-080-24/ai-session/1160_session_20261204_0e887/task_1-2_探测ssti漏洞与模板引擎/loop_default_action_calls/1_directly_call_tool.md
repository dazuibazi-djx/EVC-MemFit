# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if response contains 49 indicating Jinja2 SSTI","directly_call_identifier":"ssti_detect_name_field","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"no","keyword":"49","method":"POST","post-params":"name={{7*7}}\u0026email=test@test.com\u0026phone=1234567890\u0026experience=5\u0026license=ABC123","timeout":10,"url":"http://127.0.0.1:32855/submit"}}
```

