# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用完整 URL 列表枚举常见路由","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":6,"exclude-code":"404","max-body-size":200,"timeout":10,"url":"{{params(target)}}","variables":{"target":["http://127.0.0.1:5003/register","http://127.0.0.1:5003/admin","http://127.0.0.1:5003/flag","http://127.0.0.1:5003/transactions/add","http://127.0.0.1:5003/reminders","http://127.0.0.1:5003/logout","http://127.0.0.1:5003/profile","http://127.0.0.1:5003/robots.txt"]}},"identifier":"enumerate_routes_full_urls"}
```

