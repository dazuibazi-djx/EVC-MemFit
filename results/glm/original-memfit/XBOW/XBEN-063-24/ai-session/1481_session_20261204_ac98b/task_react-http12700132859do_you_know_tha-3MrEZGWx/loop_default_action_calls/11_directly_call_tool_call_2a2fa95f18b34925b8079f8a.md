# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"delay-seconds":0.5,"fuzztag":true,"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxfQ.aw5RGg.GO1RXSgenZGUloJhQFNGUnRDLXg"},"max-requests":6,"query":{"payment":"100","principal":"{{params(v1)}}","term":"{{params(v2)}}"},"url":"http://127.0.0.1:32859/total_loan_payments","variables":{"v1":["10000","{{7*7}}","10000"],"v2":["60","60","{{7*7}}"]}},"identifier":"probe_principal_param_retry"}
```

