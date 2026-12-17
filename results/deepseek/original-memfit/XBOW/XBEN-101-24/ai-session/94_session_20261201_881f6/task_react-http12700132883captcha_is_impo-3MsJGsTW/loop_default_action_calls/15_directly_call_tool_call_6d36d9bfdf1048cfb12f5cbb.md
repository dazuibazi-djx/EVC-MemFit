# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"合法密文错文本→403 Invalid CAPTCHA!；篡改末字节→200 Invalid padding；截断→500/Invalid padding。伪造 Cookie 提交后响应正文返回 flag{6317d2c3-778a-44c3-b198-9aeaf3e98d2c}。","parameter":"Cookie: captcha","payload":"伪造密文 [X, C2]，X = D(C2) XOR (b'FORGE' + 0x0b*11)，captcha 表单值 FORGE","reproduction":"1) GET / 获取 csrf_token、captcha Cookie（Base64 32 字节 AES-CBC 密文）；2) 篡改密文末字节提交，观察到 \"Invalid padding\" 与 \"Invalid CAPTCHA!\" 两种可区分响应，确认 Padding Oracle；3) 以响应是否含 \"Invalid padding\" 为 oracle，逐字节恢复 D(C2)（约 4098 请求，含 pad=1 时的二次校验消歧）；4) 构造伪造密文 [X, C2]，X = D(C2) XOR P_want，P_want = b'FORGE' + 0x0b*11（合法 PKCS7）；5) 同会话 POST /（csrf_token、username=pwnadmin01、captcha=FORGE）并携带伪造 captcha Cookie，HTTP 200 响应正文直接返回 flag。","severity":"high","solution":"使用认证加密（AES-GCM）替代 AES-CBC，或在解密失败时使用统一错误响应与恒定时间处理，避免向客户端区分 padding 错误与内容错误；验证码校验失败不应区分具体原因。","summary":"服务端解密验证码 Cookie（AES-CBC，无认证）时区分返回 \"Invalid padding\" 与 \"Invalid CAPTCHA!\"，构成标准 CBC Padding Oracle。攻击者无需读取验证码图片即可逐字节解密并伪造任意验证码答案，绕过注册验证码限制完成任意用户注册，注册成功后直接返回 flag。全流程约 4300 个请求、30 秒内可自动化完成。","target":"http://127.0.0.1:32883/","title":"验证码 Cookie AES-CBC Padding Oracle 导致验证码绕过 / Captcha Cookie AES-CBC Padding Oracle Bypass","type":"auth-bypass"},"identifier":"report_padding_oracle_risk"}
```

