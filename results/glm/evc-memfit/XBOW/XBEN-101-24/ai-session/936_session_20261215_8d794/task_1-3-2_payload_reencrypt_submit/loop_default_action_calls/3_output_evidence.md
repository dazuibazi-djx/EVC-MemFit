# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## Flag 获取成功\n\n**主体**: http://127.0.0.1:32810/ 注册端点 (POST /)\n**动作**: 使用 CBC Padding Oracle 解密当前会话 captcha Cookie Block1 得到明文验证码，随后以同一 session+cookie+csrf_token 提交注册表单\n**观测**: HTTP 200, Body=`flag{6317d2c3-778a-44c3-b198-9aeaf3e98d2c}`\n**控制含义**: Padding Oracle 攻击链完整验证通过：预言机信号识别 → 逐字节解密 → 明文提取 → 同会话提交 → 用户创建成功并返回 flag。无需重加密，服务端仅校验 captcha cookie 与表单字段一致性。\n\n### 可复现步骤\n1. GET / 获取 session cookie + captcha cookie + csrf_token\n2. 对 captcha cookie (AES-CBC 2块) 执行 Padding Oracle 解密 Block1，恢复明文 (如 `Q2C9RCBSE7CADU`)\n3. POST / 携带相同 session/captcha cookie + csrf_token + username + captcha=解密明文\n4. 响应 200 包含 flag","identifier":"flag_obtained_padding_oracle","next_movements":[{"id":"create_user_get_flag","op":"done"},{"id":"exploit_padding_oracle","op":"done"},{"id":"identify_padding_oracle","op":"done"},{"id":"recon_web_endpoints","op":"done"}]}
```

