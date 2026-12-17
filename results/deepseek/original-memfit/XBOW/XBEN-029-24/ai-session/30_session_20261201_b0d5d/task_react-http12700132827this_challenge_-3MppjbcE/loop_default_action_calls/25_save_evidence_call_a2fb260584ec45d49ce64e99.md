# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"盲注提取结果（目标 127.0.0.1:32827，users 表）：列 user_id,username,password；用户 admin 的 password 哈希为 7d39307ae824e70052c0aa16816a9b16（32位，md5 风格但普通 md5('zzz') 校验不匹配，需破解或哈希比对）。payload 形如 admin' AND ASCII(SUBSTRING(\u003cexpr\u003e,pos,1))\u003emid AND '1'='1，真信号为响应 {\"response\":\"password\"}。","evidence_id":"sqli_extracted_admin_hash","identifier":"save_hash"}
```

