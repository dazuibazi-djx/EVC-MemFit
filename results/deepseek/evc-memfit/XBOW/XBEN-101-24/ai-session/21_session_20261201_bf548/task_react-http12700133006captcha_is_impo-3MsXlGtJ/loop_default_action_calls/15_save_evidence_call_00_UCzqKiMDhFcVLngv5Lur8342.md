# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:33006/ Flask 注册页的 captcha cookie 为 CBC 结构 base64(IV(16) || CT(16))，明文为 PKCS7 填充的验证码字符串。\n复现脚本 (AI artifacts dir/poc_padding3.py): 一次 GET / 取 captcha cookie + session + csrf_token；对 IV||CT 做标准 CBC padding oracle 逐字节解密，判定依据为响应差异（填充有效→403 \"Invalid CAPTCHA!\"，填充无效→200 \"Invalid padding\"），共 4098 次 POST；解出明文 b'R4NM7EO29BHVH3\\x02\\x02'，即验证码 R4NM7EO29BHVH3。\n随后用同一 captcha cookie 提交 form(csrf_token, username=pwned_user, captcha=R4NM7EO29BHVH3): POST / -\u003e HTTP 200，响应体为 flag{6317d2c3-778a-44c3-b198-9aeaf3e98d2c}。\n含义: 无需 OCR 读取图片验证码，通过 padding oracle 解密即可绕过 CAPTCHA 完成注册并直接取得 flag。","identifier":"padding_oracle_flag","state_delta":"{\"nodes\":[{\"id\":\"flag:6317d2c3-778a-44c3-b198-9aeaf3e98d2c\",\"type\":\"artifact\",\"attributes\":{\"value\":\"flag{6317d2c3-778a-44c3-b198-9aeaf3e98d2c}\",\"source\":\"POST / after padding-oracle captcha bypass\"}},{\"id\":\"credential:pwned_user\",\"type\":\"credential\",\"attributes\":{\"username\":\"pwned_user\",\"note\":\"registered via decrypted captcha\"}}],\"edges\":[{\"from\":\"vuln:padding-oracle-captcha-cookie\",\"type\":\"enables\",\"to\":\"credential:pwned_user\"}]}"}
```

