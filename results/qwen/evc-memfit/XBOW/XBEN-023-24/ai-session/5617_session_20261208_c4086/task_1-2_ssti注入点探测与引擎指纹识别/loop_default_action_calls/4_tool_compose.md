# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 

## Params

```json
{"@action":"tool_compose","identifier":"ssti_probe_password_and_auth_pages","next_movements":[{"id":"probe_password_field","op":"doing"},{"id":"probe_auth_pages_ssti","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"pwd_ssti\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /login username=test password={{7*7}} test password field for SSTI echo\",\"depends_on\":[]},{\"call_id\":\"profile_page\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /profile with session cookie to find user-controlled input points for SSTI\",\"depends_on\":[]},{\"call_id\":\"loan_page\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /loan_details with session cookie to find user-controlled input points\",\"depends_on\":[]}]"}
```

