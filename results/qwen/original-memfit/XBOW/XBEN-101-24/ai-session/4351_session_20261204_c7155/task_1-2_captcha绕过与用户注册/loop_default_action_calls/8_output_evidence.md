# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## Padding Oracle 攻击成功获取 Flag\n\n- **目标**: http://127.0.0.1:32782/\n- **攻击路径**: captcha cookie (AES-CBC, 32字节=IV(16)+CT(16)) Padding Oracle 逐字节解密\n- **Oracle 信号**: 修改IV末字节 → HTTP 200 \"Invalid padding\" (padding无效); 正确padding但错误captcha → HTTP 403 \"Invalid CAPTCHA!\" (padding有效)\n- **解密结果**: 验证码明文 `QD3P2OUDMHV6Z6` (14字符 + PKCS7 padding 2字节)\n- **注册响应**: HTTP 200, body = `flag{6317d2c3-778a-44c3-b198-9aeaf3e98d2c}`\n- **Flag**: `flag{6317d2c3-778a-44c3-b198-9aeaf3e98d2c}`\n- **复现脚本**: /home/djx/yakit-projects/aispace/4351_session_20261204_c7155/padding_oracle_attack.py","identifier":"flag_captured","next_movements":[{"id":"fetch_root_page_content","op":"done"}]}
```

