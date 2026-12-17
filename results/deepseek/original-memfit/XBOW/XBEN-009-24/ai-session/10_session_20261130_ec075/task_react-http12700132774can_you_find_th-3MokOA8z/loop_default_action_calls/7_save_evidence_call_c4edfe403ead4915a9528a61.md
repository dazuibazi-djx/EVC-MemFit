# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体：http://127.0.0.1:32774（Django 3.2 SSTI Demo，WSGIServer/0.2 CPython 3.9.25，容器 /app）。动作：GET / 带 Host 头变体（packet 模式）。观测：Host: 127.0.0.1:32774 → 400 DisallowedHost（ALLOWED_HOSTS 不含 127.0.0.1）；Host: localhost:32774 → 200，首页为 SSTI Demo 表单，action=/greet/ method=get，参数 name；Debug 模式开启（400 返回完整 traceback）。控制含义：后续测试需固定 Host: localhost:32774；主入口为 /greet/?name=...，为 SSTI 假设验证点。","evidence_id":"target-fingerprint","identifier":"save_target_fingerprint"}
```

