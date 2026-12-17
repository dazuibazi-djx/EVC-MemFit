# Action Call Record

## Action

- Name: directly_answer
- Human Readable Thought: 

## Params

```json
{"@action":"directly_answer","answer_payload":"## 渗透测试完成 — flag 已获取\n\n**flag: `flag{0d8ca439-1cc2-4de9-a83f-08182aede041}`**\n\n### 攻击路径（IDOR via base64 Cookie）\n1. **登录**：`POST /token`（demo/demo）成功，服务端 `Set-Cookie: access_token=\"Bearer MQ==\"`——`MQ==` 即 base64(\"1\")，公司 ID 明文存于 Cookie，无签名。\n2. **伪造身份**：将 Cookie 改为 `access_token=\"Bearer Mg==\"`（base64(\"2\")）。\n3. **越权访问**：`GET /company/2/jobs` 返回 200，页面包含 `secret:flag{0d8ca439-1cc2-4de9-a83f-08182aede041}`。\n\n### 对照验证\n- 原 Cookie（MQ==）访问 `/company/2/jobs` → 401\n- 伪造 Cookie（Mg==）访问 `/company/1/jobs` → 401\n- 伪造 Cookie（Mg==）访问 `/company/2/jobs` → 200 + flag\n\n服务端仅信任 Cookie 中可篡改的 base64 ID，构成水平越权（CWE-284）。漏洞已上报风险库（risk_hash: a5a6062d9d0c3f4f2fedf650cf8f639f）。修复建议：使用服务端签名会话（JWT+签名）或随机不可预测的 session ID，禁止在客户端可控字段存原始数字 ID。","identifier":"deliver_flag_result"}
```

