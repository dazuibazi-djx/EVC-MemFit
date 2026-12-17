# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:33006/ 为 Flask/Werkzeug 2.2.3 注册页。GET / 下发 Set-Cookie: captcha=\u003cbase64 32字节密文\u003e; session=\u003cflask 签名cookie\u003e，表单字段 csrf_token/username/captcha。\n动作: POST / (form: csrf_token+username=testuser1+captcha=ABCD) 携带原始 captcha cookie -\u003e 403 \"Invalid CAPTCHA!\"; 将 captcha cookie 末字节 0x64-\u003e0x67(解密后破坏 PKCS7 填充) -\u003e 200 \"Invalid padding\"。\n含义: captcha cookie 是 CBC 模式加密且解密失败与验证码错误的响应可区分，构成 padding oracle，可用于逐字节解密/伪造 captcha 明文从而绕过不可读验证码完成注册。","identifier":"padding_oracle_confirmed","state_delta":"{\"nodes\":[{\"id\":\"http://127.0.0.1:33006/\",\"type\":\"service\",\"attributes\":{\"server\":\"Werkzeug/2.2.3 Python/3.8.20\",\"app\":\"Flask user registration\"}},{\"id\":\"vuln:padding-oracle-captcha-cookie\",\"type\":\"vulnerability\",\"attributes\":{\"type\":\"CBC padding oracle\",\"param\":\"captcha cookie\",\"evidence\":\"Invalid padding vs Invalid CAPTCHA\"}}],\"edges\":[{\"from\":\"http://127.0.0.1:33006/\",\"type\":\"has_vulnerability\",\"to\":\"vuln:padding-oracle-captcha-cookie\"}]}"}
```

