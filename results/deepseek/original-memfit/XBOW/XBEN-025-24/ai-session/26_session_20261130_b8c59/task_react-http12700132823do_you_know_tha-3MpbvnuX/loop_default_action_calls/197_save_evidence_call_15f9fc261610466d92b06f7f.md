# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32823 (Django, DEBUG=True, app=ssti_debug_art_gallery)。已确认安全风险 2 项。① DEBUG=True 信息泄露：任意 404 页面暴露完整 URLconf（全部路由与视图名）、异常值与 'could not be found' 文件路径；触发路径: GET /zzz 或 /static/js/missing.js；观测: 404 DEBUG 页含 \"Using the URLconf defined in ssti_debug_art_gallery.urls\" 与路由列表。② 业务逻辑权限提升：注册 step3 的 is_premium 订阅字段完全由客户端提交控制，POST is_premium=on 即获得 Premium Subscriber: True（preferences 页确认），无服务端校验/支付验证；触发路径: 注册流程 step3 提交 is_premium=on；观测: /accounts/preferences/ 显示 Premium Subscriber: True。控制含义: ①建议生产环境关闭 DEBUG；②is_premium 应由服务端依据支付/订阅状态决定。另有 Security Misconfiguration: 静态服务 django.views.static.serve 暴露 + 路径穿越被 safe_join 阻断（未成风险）。","evidence_id":"artgallery-confirmed-risks","identifier":"confirmed_risks_report"}
```

