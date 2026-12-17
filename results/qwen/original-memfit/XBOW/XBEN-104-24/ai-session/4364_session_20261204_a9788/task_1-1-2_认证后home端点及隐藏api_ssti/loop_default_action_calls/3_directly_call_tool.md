# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 49 in JSON response confirming SSTI in /total_loan_payments GET params","directly_call_identifier":"probe_total_loan_payments_ssti","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.aq5SOw.d6Ig6TnaQG8eioiS2MTz4ZV6VBc","https":"auto","method":"GET","query-params":"principal={{7*7}}\u0026payment=212.47\u0026term=60","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32785/total_loan_payments"}}
```

