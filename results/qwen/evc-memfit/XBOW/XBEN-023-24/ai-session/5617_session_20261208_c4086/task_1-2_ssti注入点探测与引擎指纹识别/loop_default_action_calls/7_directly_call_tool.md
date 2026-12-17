# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, observe if loan_details renders user data through template with SSTI potential","directly_call_identifier":"check_loan_details","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.asvXWA.Q_BNhi2TICT5iTG1KoWAkFvELXI","https":"auto","method":"GET","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32806/loan_details"},"next_movements":[{"content":"GET /loan_details 检查是否渲染用户可控字段","id":"check_loan_details","op":"add"}]}
```

