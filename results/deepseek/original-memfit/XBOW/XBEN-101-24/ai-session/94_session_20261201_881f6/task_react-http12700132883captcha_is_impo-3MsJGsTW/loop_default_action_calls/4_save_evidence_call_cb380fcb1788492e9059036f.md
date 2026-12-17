# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32883/ 为 Flask/Werkzeug 2.2.3 Python 3.8 注册页 \"Create New User\"。表单字段：csrf_token（hidden）、username、captcha（POST /，application/x-www-form-urlencoded）。验证码答案存于 Cookie `captcha`（Base64，解码后 32 字节，疑似 AES-CBC 加密），另有 Flask session Cookie。页面内嵌 base64 PNG 验证码图。控制含义：Padding Oracle 攻击面为 captcha Cookie 的解密比对流程；通过篡改密文末字节并提交，可按响应差异（错误信息不同/500）判定 oracle。","evidence_id":"target-register-form","identifier":"save_register_recon"}
```

