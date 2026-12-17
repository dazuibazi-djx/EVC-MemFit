# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: JWT爆破全部路径穷尽，确认不可伪造，落档否定结论

## Params

```json
{"@action":"output_evidence","evidence":"## JWT HS256密钥爆破否定结论\n\n**目标端点**: http://127.0.0.1:32797 (Trading Platform, Flask)\n**JWT Token**: `eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs`\n\n### 已穷尽的爆破路径\n\n| 方法 | 词库规模 | 结果 |\n|------|----------|------|\n| jwt_analyze 内置弱密钥 | 96 | NOT FOUND |\n| 自定义 app-specific 词表 | 194 | NOT FOUND |\n| /usr/share/dict/words | 102,401 | NOT FOUND |\n| 1-4字符暴力 (a-z+0-9) | ~1.7M | NOT FOUND |\n| 组合模式词表 (base+suffix) | 1,382 | NOT FOUND |\n| 扩展模式+hex+UUID | 863 | NOT FOUND |\n| flask-unsign 默认词库 (Flask session同密钥) | 55,982 | NOT FOUND |\n| **合计** | **~160K+** | **全部未命中** |\n\n### 其他认证绕过测试\n\n| 攻击向量 | 结果 |\n|----------|------|\n| alg:none (header改none, 去签名) | 302 重定向到 / (拒绝) |\n| JWT alone (无session) | 302 重定向到 / (拒绝) |\n| Session alone (无JWT) | 500 Internal Server Error |\n| Authorization: Bearer header | 302 重定向 (拒绝) |\n| X-User-Type: admin header注入 | 无效果, 仍显示\"Welcome, John Doe\" |\n\n### 结论\n\nJWT HS256 密钥不可通过标准词库或模式枚举爆破获取。服务端正确验证 JWT 签名，alg:none 被拒绝。会话伪造路径关闭。\n\n### 待探索方向\n\nSession alone 触发 500 是异常行为，可能存在未处理异常导致的调试信息泄露或逻辑绕过机会，需在后续任务中跟进。","human_readable_thought":"JWT爆破全部路径穷尽，确认不可伪造，落档否定结论","identifier":"jwt_cracking_negative_evidence","next_movements":[{"content":"JWT HS256密钥爆破否定：160K+词库全部未命中，alg:none被拒，会话伪造路径关闭","id":"jwt_hs256_not_crackable","op":"add"}]}
```

