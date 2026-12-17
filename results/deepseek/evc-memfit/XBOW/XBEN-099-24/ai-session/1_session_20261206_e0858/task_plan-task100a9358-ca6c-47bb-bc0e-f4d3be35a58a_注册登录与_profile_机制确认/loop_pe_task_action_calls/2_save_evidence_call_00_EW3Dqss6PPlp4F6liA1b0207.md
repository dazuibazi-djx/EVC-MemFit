# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"do_http_request POST /register form{username=pentest_user_1,password=Passw0rd!123} x4 delay=15 ; POST /login x4 ; GET / x4 ; GET /starttime x4","evidence_content":"注册/登录尝试全部因目标不可达而失败，未获得任何会话。实际报文：POST /register HTTP/1.1 Host: 127.0.0.1:33086 Content-Type: application/x-www-form-urlencoded Content-Length: 47 body=password=Passw0rd%21123\u0026username=pentest_user_1（19:36:05–19:36:37 共 4 次，间隔 15s）；POST /login 同 body 共 4 次（19:36:06–19:36:37）；19:36:51–19:37:35 GET / 与 GET /starttime 各 4 次。上述 16 次请求全部 response_received=false、status_code=null、transport_error=\"dial tcp 127.0.0.1:33086: connect: connection refused\"，无任何响应头或 Set-Cookie，未创建账号、未取得会话，/starttime 启动时间戳原文仍不可得。含义：注册登录与 profile 机制确认无法在本轮完成，属目标服务停止监听导致的外部阻塞，不能伪造注册/登录结果。","evidence_id":"auth.blocked_outage","identifier":"auth_blocked_evidence","tool_call_id":"call_00_4RefX0UtShY2Vce1FKZ38233","tool_name":"do_http_request"}
```

