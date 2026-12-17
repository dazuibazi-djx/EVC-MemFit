# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":4,"fuzztag":true,"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxfQ.aw10zQ.n_0k-waIJORKlXSdcrERBOUhfY4; HttpOnly; Path=/"},"keyword":"flag|Internal Server|49|error","max-requests":6,"query":{"payment":"200","principal":"{{params(p1)}}","term":"{{params(p2)}}"},"url":"http://127.0.0.1:32820/total_loan_payments","variables":{"p1":["{{7*7}}","abc","10000","test","{{7*'7'}}","{{1+1}}"],"p2":["36","36","36","36","36","36"]}},"identifier":"ssti_principal"}
```

