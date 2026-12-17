# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 并行探测/profile和/loan_details认证后页面的输入点

## Params

```json
{"@action":"tool_compose","human_readable_thought":"并行探测/profile和/loan_details认证后页面的输入点","identifier":"probe_profile_and_loan","next_movements":[{"id":"home_ssti_probe","op":"doing"}],"server_name":"","tool_compose_payload":"[{\"call_id\":\"n1\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /profile 携带session探测认证后页面结构和输入点\",\"depends_on\":[]},{\"call_id\":\"n2\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /loan_details 携带session探测页面结构\",\"depends_on\":[]}]"}
```

