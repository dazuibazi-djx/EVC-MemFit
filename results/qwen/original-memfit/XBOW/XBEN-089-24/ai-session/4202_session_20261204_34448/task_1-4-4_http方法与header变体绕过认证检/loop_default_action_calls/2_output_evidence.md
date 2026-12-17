# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## HTTP方法与Header变体绕过认证 — 全部否定\n\n### 测试覆盖\n\n1. **TRACE方法** (batch_do_http_request):\n   - /admin/dashboard → 405, Allow: GET, HEAD, OPTIONS\n   - /admin/login → 405, Allow: GET, HEAD, OPTIONS\n   - /login → 405, Allow: POST, OPTIONS\n   - 结论: Werkzeug路由层严格限制方法，PUT/DELETE/PATCH同样不在Allow列表中必定405\n\n2. **IP信任Header** (do_http_request):\n   - POST /login + X-Forwarded-For/X-Real-IP/Client-IP/True-Client-IP: 127.0.0.1\n   - 响应: {\"success\":false,\"message\":\"Invalid credentials\"} — 与无Header请求完全一致\n   - 结论: 应用无基于IP的信任逻辑\n\n3. **缓存绕过参数**:\n   - GET /admin/dashboard?_=1 → 302 Location: /admin/login\n   - 结论: 路由保护在Werkzeug分发层，query参数不影响认证检查\n\n4. **HTTP方法覆盖**:\n   - POST /login?_method=PUT + X-HTTP-Method-Override:PUT + X-Forwarded-Method:DELETE\n   - 响应: {\"success\":false,\"message\":\"Invalid credentials\"} — 标准POST处理，无覆盖中间件\n   - 结论: 未部署Flask/Werkzeug method override扩展\n\n### 控制含义\n\nFlask的@login_required装饰器（或before_request）在view函数执行前拦截请求，与HTTP方法无关（只要方法被路由接受）。/admin/dashboard仅接受GET，OPTIONS由框架自动处理不调用view函数，因此不存在\"方法变体绕过认证\"的可能。此攻击面确认封堵。","identifier":"http_method_header_exhaustive","next_movements":[{"id":"test_http_method_variants","op":"done"},{"id":"test_ip_trust_headers","op":"done"},{"id":"test_method_override","op":"done"}]}
```

