# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 默认凭据全部401，尝试注册端点和更多凭据组合

## Params

```json
{"@action":"tool_compose","human_readable_thought":"默认凭据全部401，尝试注册端点和更多凭据组合","identifier":"probe_register_and_auth","next_movements":[{"id":"brute_login_credentials","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"probe_register\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /register 尝试注册新账号\",\"depends_on\":[]},{\"call_id\":\"probe_nourl\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /view_prescriptions 无认证态直接访问看响应\",\"depends_on\":[]},{\"call_id\":\"probe_creds\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /login 尝试 user/user\",\"depends_on\":[]},{\"call_id\":\"probe_flag\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /login 尝试 flag/flag\",\"depends_on\":[]}]"}
```

