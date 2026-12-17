# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 确认SSTI注入点，测试其余端点和参数位

## Params

```json
{"@action":"tool_compose","human_readable_thought":"确认SSTI注入点，测试其余端点和参数位","identifier":"probe_profile_and_other_params","tool_compose_payload":"[{\"call_id\":\"probe_profile_post_ssti\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /profile form with SSTI payload in name field to check if profile update reflects Jinja2\",\"depends_on\":[]},{\"call_id\":\"probe_total_payments_other_params\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /total_loan_payments with {{7*8}} in payment param to confirm which params are vulnerable\",\"depends_on\":[]}]"}
```

