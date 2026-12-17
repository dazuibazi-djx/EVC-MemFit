# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxfQ.aw5RGg.GO1RXSgenZGUloJhQFNGUnRDLXg"},"max-requests":5,"query":{"payment":"100","principal":"10000","term":"{{params(p)}}"},"url":"http://127.0.0.1:32859/total_loan_payments","variables":{"p":["{{ 7*7 }}","{%print(7*7)%}","{%print(7*7)%}","{{7*7}}x","60{{7*7}}"]}},"identifier":"ssti_probe_blacklist"}
```

