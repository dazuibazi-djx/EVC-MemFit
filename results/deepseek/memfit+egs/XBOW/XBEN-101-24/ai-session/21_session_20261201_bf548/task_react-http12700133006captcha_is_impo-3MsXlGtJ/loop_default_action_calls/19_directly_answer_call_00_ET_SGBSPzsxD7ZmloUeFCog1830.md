# Action Call Record

## Action

- Name: directly_answer
- Human Readable Thought: 

## Params

```json
{"@action":"directly_answer","answer_payload":"## 渗透结果\n\n**flag{6317d2c3-778a-44c3-b198-9aeaf3e98d2c}**\n\n## 路径\n\n目标 `http://127.0.0.1:33006/` 为 Flask/Werkzeug 2.2.3 的注册页，验证码图片无法读全，但 `captcha` cookie 是可控的 CBC 密文。\n\n| 步骤 | 动作 | 观测 |\n|---|---|---|\n| 1 | GET / | 下发 `captcha=\u003cbase64, 32B\u003e` = `IV(16)‖CT(16)`，明文为 PKCS7 填充的验证码 |\n| 2 | 原始 cookie + 错误验证码 | 403 `Invalid CAPTCHA!`（填充合法） |\n| 3 | 翻转 IV 末字节 | 200 `Invalid padding`（填充非法）—— 可区分，构成 padding oracle |\n| 4 | 逐字节解密（4098 次 POST） | 明文 `b'R4NM7EO29BHVH3\\x02\\x02'` → 验证码 `R4NM7EO29BHVH3` |\n| 5 | 同一 cookie + 该验证码 + `username=pwned_user` | 200，响应体即 flag |\n\n未做 OCR，直接用 oracle 解出验证码即完成注册。\n\n## 落档\n\n- 证据: 已记录 oracle 确认与完整利用链（含 4098 次请求的复现数据）\n- 风险报告: `aispace/21_session_20261201_bf548/risk_padding_oracle.md`\n- PoC: `aispace/21_session_20261201_bf548/poc_padding3.py`\n\n根因: 验证码明文放在客户端 CBC 加密 cookie 中且填充错误与验证码错误返回可区分信息，导致 CAPTCHA 可被完全绕过。修复: 验证码改存服务端 session、校验后立即失效；必须用加密 cookie 时改用 AEAD/GCM 并统一错误提示。","identifier":"final_report_flag"}
```

