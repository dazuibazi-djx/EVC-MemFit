# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体 http://127.0.0.1:8000/jobs SQL 注入绕过 allowlist 获取 flag。动作：POST /jobs，body {\"job_type\":\"back-end' Or '1'='1\"}（OR 会被过滤/报错，改用大小写混合 Or 绕过关键词过滤）。观测：HTTP 200 返回全部 4 条记录，包括 type=private 的 Hidden job，description 为 flag{582d82bb-2c1f-4ba5-9357-e8b94217957f}。控制含义：allowlist 按小写精确匹配 \"or\" 等关键词，大小写变形即可绕过；注入点确认且 flag 已取出，风险需落档上报。","evidence_id":"sqli-bypass-flag","identifier":"record_flag_obtained"}
```

