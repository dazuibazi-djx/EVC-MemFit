# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32770/dashboard, X-UserId 头。动作: 8 个 SQLi payload fuzz。观测: 以 10032 开头的注入串（含 OR/||/UNION SELECT）全部 200 Welcome John Doe；不含 10032 前缀的注入串 400 invalid UserID；行为等价于 Python int()/strip() 提取前导数字。控制含义: 无 SQL 注入，X-UserId 经 int() 转换，认证绕过已确认上报；flag 不在 dashboard。待测: /dashboard 页面是唯一登录后页面，flag 可能在响应头、cookie、或 test 以外用户名（test 是唯一用户）。下一步检查 /dashboard 完整响应头与 /logout、静态目录、其他 HTTP 方法。","evidence_id":"trading-platform-sqli-negative","identifier":"save_sqli_negative"}
```

