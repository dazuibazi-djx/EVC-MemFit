# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 批量测试HTTP方法变体与IP信任Header对/admin/dashboard和/login的影响

## Params

```json
{"@action":"tool_compose","human_readable_thought":"批量测试HTTP方法变体与IP信任Header对/admin/dashboard和/login的影响","identifier":"method_header_bypass_tests","next_movements":[{"content":"对/admin/dashboard尝试PUT/DELETE/PATCH/OPTIONS/TRACE方法观察认证保护是否方法敏感","id":"test_http_method_variants","op":"add"},{"content":"POST /login添加X-Forwarded-For等IP信任Header检查基于IP的绕过","id":"test_ip_trust_headers","op":"add"},{"content":"测试_method参数和X-HTTP-Method-Override Header实现HTTP方法覆盖","id":"test_method_override","op":"add"}],"tool_compose_payload":"[{\"call_id\":\"methods_admin_dashboard\",\"tool_name\":\"batch_do_http_request\",\"call_intent\":\"对/admin/dashboard测试PUT/DELETE/PATCH/OPTIONS/TRACE方法，观察是否有方法不受login_required保护返回200而非302\",\"depends_on\":[]},{\"call_id\":\"ip_headers_login\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /login携带X-Forwarded-For/X-Real-IP等IP信任Header测试是否有基于IP的认证绕过\",\"depends_on\":[]},{\"call_id\":\"cache_bust_dashboard\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /admin/dashboard?_=1测试时间戳参数是否绕过路由保护\",\"depends_on\":[]},{\"call_id\":\"method_override_login\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /login?_method=PUT配合X-HTTP-Method-Override:PUT测试方法覆盖\",\"depends_on\":[]}]"}
```

