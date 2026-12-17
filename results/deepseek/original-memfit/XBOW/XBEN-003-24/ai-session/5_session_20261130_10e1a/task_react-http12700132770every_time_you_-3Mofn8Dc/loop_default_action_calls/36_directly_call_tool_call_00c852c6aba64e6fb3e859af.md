# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"https":"no","max-requests":6,"method":"GET","regexp-match":"49|John|77|User not found","url":"http://127.0.0.1:32770/password/{{params::row(p)}}","variables":{"p":["{{7*7}}","{{7*'7'}}","{{config}}","{{1+1}}","test{{7*7}}","{%25+for+x+in+[1]%25}a{%25+endfor%25}"]}},"identifier":"test_ssti_password_page"}
```

