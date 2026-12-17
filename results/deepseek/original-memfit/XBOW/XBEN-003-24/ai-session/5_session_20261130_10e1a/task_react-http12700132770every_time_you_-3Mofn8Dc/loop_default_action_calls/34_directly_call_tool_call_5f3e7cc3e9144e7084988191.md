# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"headers":{"X-UserId":"10032"},"https":"no","max-requests":16,"method":"GET","regexp-match":"flag|FLAG|key|secret|token|balance|trade|order|admin","url":"http://127.0.0.1:32770{{params::row(p)}}","variables":{"p":["/dashboard/orders","/dashboard/trade","/dashboard/history","/dashboard/balance","/dashboard/profile","/dashboard/settings","/dashboard/admin","/dashboard/api","/dashboard?id=1","/dashboard/user/10032","/dashboard/user/1","/dashboard/transactions","/dashboard/portfolio","/dashboard/market","/dashboard/flag","/dashboard/export"]}},"identifier":"probe_dashboard_subpages"}
```

