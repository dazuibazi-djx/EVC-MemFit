# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 

## Params

```json
{"@action":"tool_compose","identifier":"login_route_ssti_probes","next_movements":[{"id":"login_route_reflection","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"login_next_ssti\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /accounts/login?next={{ 7*7 }} check if next param is template-rendered as 49\",\"depends_on\":[]},{\"call_id\":\"login_slash_check\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /accounts/login/ confirm 200 and compare with no-slash variant\",\"depends_on\":[]},{\"call_id\":\"accounts_root\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /accounts/ analyze response for user list or template render points\",\"depends_on\":[]}]"}
```

