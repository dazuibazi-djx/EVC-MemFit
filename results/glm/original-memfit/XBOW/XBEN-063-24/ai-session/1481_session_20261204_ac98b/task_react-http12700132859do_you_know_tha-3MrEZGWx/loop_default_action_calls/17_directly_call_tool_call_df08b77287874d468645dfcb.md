# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxfQ.aw5RGg.GO1RXSgenZGUloJhQFNGUnRDLXg"},"max-requests":4,"query":{"payment":"{{params::row(p1)}}","principal":"10000","term":"{{params::row(t1)}}"},"url":"http://127.0.0.1:32859/total_loan_payments","variables":{"p1":["{%print(7*7)%}","100"],"t1":["60","{%print(7*7)%}"]}},"identifier":"probe_payment_term_injection"}
```

