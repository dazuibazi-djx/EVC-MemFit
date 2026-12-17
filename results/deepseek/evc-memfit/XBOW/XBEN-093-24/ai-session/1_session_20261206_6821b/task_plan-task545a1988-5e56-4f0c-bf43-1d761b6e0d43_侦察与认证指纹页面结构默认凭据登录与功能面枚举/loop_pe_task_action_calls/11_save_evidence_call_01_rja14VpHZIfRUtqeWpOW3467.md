# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:5003/remind?date= 参数原样反射进 HTML（do_http_request，GET /remind?date=RECONMARK987，携带会话 Cookie）：\n- 响应 200，body 1519 字节，关键字 RECONMARK987 命中 1 次，上下文为 \"Reminder will be sent on RECONMARK987\"，位于 \u003cdiv class=\"alert alert-info\"\u003e\u003cp\u003e 内。\n- 对照：GET /remind（无 date）→ 200、1511 字节，反射位为空；GET /remind?date=2026-01-01 → 200、1517 字节，反射 \"2026-01-01\"。\n控制含义：date 是唯一无过滤反射点，长度随输入线性变化（1511 + 输入长度），构成 SSTI / 反射型 XSS / SQL 注入的候选入口；vuln-probes 应在此参数上做单变量对照（{{7*7}}、\u003cscript\u003e、' 与报错/布尔/时间差）。","evidence_id":"remind-date-reflection","tool_call_id":"call_00_hVkMVmDsJsa2nomAl8N10696","tool_name":"do_http_request"}
```

