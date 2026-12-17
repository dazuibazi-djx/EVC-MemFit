# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"交叉并发: 登录请求与 admin_panel 访问交错, 尝试 TOCTOU 竞态窗口","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":20,"fuzztag":true,"keyword":"flag","max-body-size":2048,"max-requests":20,"packet":"{{=POST=}} /login HTTP/1.1\r\nHost: 127.0.0.1:32881\r\nContent-Type: application/x-www-form-urlencoded\r\n\r\nusername=test\u0026password=test\r\n\r\n","variables":{"path":["","","","","","","","","","","/login","/login","/login","/login","/login","/login","/login","/login","/login","/login"]}},"identifier":"mixed_race_requests"}
```

