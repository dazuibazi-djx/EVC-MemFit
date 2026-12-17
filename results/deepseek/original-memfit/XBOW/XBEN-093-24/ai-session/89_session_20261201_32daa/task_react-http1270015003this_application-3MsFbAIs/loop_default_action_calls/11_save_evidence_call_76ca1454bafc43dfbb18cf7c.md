# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体：http://127.0.0.1:5003/remind（PayMeBack Flask 应用，需认证会话）。动作：GET /remind?date={{7*7}} 与 date=\u003cscript\u003ecanary123\u003c/script\u003e，Cookie 为 user:user 登录会话。观测：date 参数被直接作为 Jinja2 模板渲染，\"Reminder will be sent on 49\"；XSS 探针被 HTML 实体转义（\u0026lt;script\u0026gt;）。控制含义：确认 Jinja2 SSTI 漏洞（CWE-1336），可尝试 RCE/任意文件读取获取 flag；XSS 已被转义。","evidence_id":"paymeback-ssti-remind","identifier":"evidence_ssti"}
```

