# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"登录查询结构确认（127.0.0.1:32827/index.php）：SELECT 只返回 1 列（password），即 SELECT password FROM users WHERE username='$u' AND password=md5('$p') 形态。证据：xxx' OR '1'='1 → \"password\"（有行），xxx' AND '1'='1 → \"username\"（无行，说明 WHERE 同时过滤 password），UNION SELECT 'zzz'（单列）→ \"password\" 有行但 md5('zzz') 不等于提交的 'zzz' 所以校验失败。控制含义：SQL 在 WHERE 中同时校验 md5(password)，成功登录需要 WHERE 匹配且 md5 匹配，可用注入构造恒真 password 比较，如 xxx' OR '1'='1 得到行但密码错；正确绕过形如 xxx' OR md5('zzz')='md5hash' 使 WHERE password=md5('zzz') 成立，即可用密码 zzz 登录。","evidence_id":"login_query_shape","identifier":"save_query_shape"}
```

