# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:5003/remind?date= 参数原样反射进 HTML（do_http_request，本次执行，GET /remind?date=RECONMARK987，携带会话 Cookie，keyword=RECONMARK987 命中 1 次）：\n- 响应 200，body 1519 字节，反射位置上下文为 `\u003cdiv class=\"alert alert-info\"\u003e\u003cp\u003e Reminder will be sent on RECONMARK987 \u003c/p\u003e\u003c/div\u003e`。\n- 对照：同批 GET /remind?date=2026-01-01 → 200、1517 字节，反射 \"2026-01-01\"；GET /remind（无 date，首次执行）→ 200、1511 字节，反射位为空。长度随输入线性增长（1511 + 输入长度）。\n控制含义：date 是应用唯一无过滤反射点，构成 SSTI / 反射型 XSS / SQL 注入候选入口；vuln-probes 应在此参数上做单变量对照（{{7*7}}、\u003cscript\u003ealert(1)\u003c/script\u003e、单引号与布尔/时间差），命中后可延伸至读取数据库中的 flag。","evidence_id":"remind-date-reflection","identifier":"a2_save_remind_reflection","tool_call_id":"call_01_J6DAXacichonLq87rNis7509","tool_name":"do_http_request"}
```

