# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, observe diverse status codes (200, 302, 403, 404) to locate hidden API routes","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32788/","concurrent":10,"method":"GET","paths":"/api/v1/accounts\n/api/v1/transactions\n/api/v1/balance\n/api/v1/trades\n/api/v1/portfolio\n/api/v1/users\n/api/account\n/api/user/current\n/dashboard/list\n/dashboard/data\n/dashboard/users\n/dashboard/report\n/app/api\n/admin/dashboard\n/proxy/api\n/resource/accounts\n/v1/profile\n/service/user\n/api/auth/me\n/rest/transactions","redirect-times":0,"timeout":15},"identifier":"concurrent_api_route_enumeration","next_movements":[]}
```

