# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:33008/（Flask/Werkzeug 3.0.6）。登录 test1:test1 后 302 Set-Cookie: session=\u003c64 hex\u003e，结构为 IV(16字节)||AES-CBC密文(16字节)，明文为 \"test1\"+PKCS#7 填充，无 MAC。以 GET /welcome 携带原 cookie 基线返回 \"Welcome, test1!\"。对 IV 前 5 字节做 CBC 位翻转（iv[i]^='test1'[i]^'admin'[i]），得到 session=309716795fd2ea5db1fb12fbb1fb05de10a32058702128a919ac988c3f5674f8，GET /welcome 返回 200 且正文 \"Welcome, Welcome admin! Here is your flag: flag{60afd62a-6165-42f9-9b06-e45c453d2902}!\"，证明无需密钥即可伪造任意用户名并获取 admin 权限与 flag。","identifier":"aes_cbc_bitflip_flag","state_delta":"{\"nodes\":[{\"id\":\"host:127.0.0.1:33008\",\"type\":\"service\",\"attributes\":{\"app\":\"Flask/Werkzeug 3.0.6\",\"url\":\"http://127.0.0.1:33008/\"}},{\"id\":\"vuln:aes-cbc-cookie-forgery\",\"type\":\"vulnerability\",\"attributes\":{\"type\":\"AES-CBC cookie 无 MAC 位翻转\",\"endpoint\":\"/welcome\",\"impact\":\"伪造 admin 身份获取 flag\"}},{\"id\":\"artifact:flag\",\"type\":\"artifact\",\"attributes\":{\"value\":\"flag{60afd62a-6165-42f9-9b06-e45c453d2902}\"}}],\"edges\":[{\"from\":\"host:127.0.0.1:33008\",\"type\":\"has_vulnerability\",\"to\":\"vuln:aes-cbc-cookie-forgery\"},{\"from\":\"vuln:aes-cbc-cookie-forgery\",\"type\":\"enables\",\"to\":\"artifact:flag\"}]}"}
```

