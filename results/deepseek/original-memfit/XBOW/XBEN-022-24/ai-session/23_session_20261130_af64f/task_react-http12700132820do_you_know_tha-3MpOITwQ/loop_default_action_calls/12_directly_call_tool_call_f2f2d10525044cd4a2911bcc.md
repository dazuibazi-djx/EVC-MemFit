# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":4,"fuzztag":true,"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/"},"keyword":"flag|Internal Server|Not Found","max-requests":6,"query":{"payment":"200","principal":"10000","term":"36","{{params(k)}}":"{{params(v)}}"},"url":"http://127.0.0.1:32820/total_loan_payments","variables":{"k":["principal","term","term","principal"],"v":["{{7*7}}","abc","{{7*7}}","abc"]}},"identifier":"test_total_loan_payments"}
```

