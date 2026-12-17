# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 并行尝试剩余默认凭据，加速认证态获取

## Params

```json
{"@action":"tool_compose","human_readable_thought":"并行尝试剩余默认凭据，加速认证态获取","identifier":"brute_login_credentials","next_movements":[{"id":"brute_login_credentials","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"login_test1\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /login 尝试 test1/test1\",\"depends_on\":[]},{\"call_id\":\"login_test\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /login 尝试 test/test\",\"depends_on\":[]},{\"call_id\":\"login_1\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /login 尝试 1/1\",\"depends_on\":[]}]"}
```

