# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"exclude-code":"404","fuzztag":true,"include-code":"200,201,204,301,302,401,403,405,500,501","max-body-size":300,"max-requests":50,"url":"http://127.0.0.1:32912{{params(p)}}","variables":{"p":["/console","/static/","/static/css/","/static/js/","/app.py","/main.py","/server.py","/source","/src","/.git/config","/static/..%2fapp.py","/static/%2e%2e/app.py","/static/%2e%2e%2f%2e%2e%2fetc%2fpasswd","/order","/orders","/portfolio","/positions","/stocks","/stock/AAPL","/quote","/market","/invest","/deposit","/withdraw","/transfer","/payment","/payments","/transaction","/transactions","/history","/messages","/inbox","/notifications","/report","/reports","/export","/download","/upload","/files","/file","/admin/login","/administrator","/superuser","/manager","/staff","/internal","/debug","/actuator","/metrics"]}},"identifier":"route_enum_round2"}
```

