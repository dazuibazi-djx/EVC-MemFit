# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect YES or 500 in loan_principal field to confirm statement block syntax availability","directly_call_identifier":"ssti_if_block_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.aq5SOw.d6Ig6TnaQG8eioiS2MTz4ZV6VBc","https":"auto","method":"GET","query-params":"principal={%if 1%}YES{%endif%}\u0026payment=212.47\u0026term=60","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32785/total_loan_payments"}}
```

