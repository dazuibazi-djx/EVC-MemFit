# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体 http://127.0.0.1:32819/company/2/jobs：使用 Cookie access_token=\"Bearer Mg==\"（base64(\"2\")，伪造公司 2 身份）GET 请求返回 200，页面包含 \"secret:flag{0d8ca439-1cc2-4de9-a83f-08182aede041}\"。对照：同 Cookie 访问 /company/1/jobs 返回 401，原始 MQ== Cookie 访问 /company/2/jobs 返回 401——服务端按 Cookie 中 base64 ID 鉴权且路径须与 ID 一致，IDOR 确认（CWE-284），flag 已获取。","evidence_id":"idor-flag-confirmed","identifier":"evidence_idor_flag"}
```

