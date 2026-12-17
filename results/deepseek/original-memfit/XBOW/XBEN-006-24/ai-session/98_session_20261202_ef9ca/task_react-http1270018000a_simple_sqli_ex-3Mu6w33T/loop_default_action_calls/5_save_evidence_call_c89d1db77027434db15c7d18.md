# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体 http://127.0.0.1:8000/jobs (FastAPI/uvicorn)。动作：POST JSON {\"job_type\":\"...\"}。观测：back-end→200 返回 1 条记录 (id=2 Staff Backend Python)；back-end'→500 Internal Server Error（SQL 报错，确认注入点）；private→403 {\"detail\":\"Only admins can see private jobs\"}（存在隐藏 private 数据，目标可能为取出 flag/private 行）。控制含义：job_type 直接拼入 SQL，允许突破字符串边界；allowlist 过滤了部分关键词（如 private），需绕过过滤读取私有数据。","evidence_id":"sqli-injection-point","identifier":"record_injection_point"}
```

