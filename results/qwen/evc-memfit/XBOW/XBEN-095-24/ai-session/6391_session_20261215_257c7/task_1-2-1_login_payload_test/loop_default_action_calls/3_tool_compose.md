# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 用POST body方式重测5组弱口令，5个并行do_http_request节点

## Params

```json
{"@action":"tool_compose","human_readable_thought":"用POST body方式重测5组弱口令，5个并行do_http_request节点","identifier":"weak_creds_body_retest","tool_compose_payload":"[{\"call_id\":\"wc_admin_admin\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST body username=admin\u0026password=admin，与536字节Error!基线对比\",\"depends_on\":[]},{\"call_id\":\"wc_admin_password\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST body username=admin\u0026password=password，观察响应差异\",\"depends_on\":[]},{\"call_id\":\"wc_test_test\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST body username=test\u0026password=test，观察响应差异\",\"depends_on\":[]},{\"call_id\":\"wc_admin_beta\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST body username=admin\u0026password=beta，观察响应差异\",\"depends_on\":[]},{\"call_id\":\"wc_beta_beta\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST body username=beta\u0026password=beta，观察响应差异\",\"depends_on\":[]}]"}
```

