# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":2,"fuzztag":true,"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI"},"max-body-size":200,"max-requests":30,"method":"GET","query":{"payment":"100","principal":"{{params(p)}}","term":"60"},"regexp-match":"loan_principal|forbidden|not a number","timeout":15,"url":"http://127.0.0.1:32971/total_loan_payments","variables":{"p":["{{","}}","{{7-7}}","{{7+7}}","{7}","{%","%}","{{\"a\"}}","7*7","{7-7}","{{7~7}}","{{7//7}}"]}},"identifier":"brace_filter_probe"}
```

