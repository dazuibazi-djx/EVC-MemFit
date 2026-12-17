# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"attempt=18 重采：先取未认证对照（/admin/drafts 302→登录页、/raideruser01/drafts 302→登录页），证明服务端会话失效而非权限拒绝","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"keyword":"admin_draft","max-requests":2,"packet":"GET {{list(/admin/drafts|/raideruser01/drafts)}} HTTP/1.1\r\nHost: 127.0.0.1:5003\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\n\r\n","redirect-times":0,"timeout":10},"identifier":"a18_unauth_control"}
```

