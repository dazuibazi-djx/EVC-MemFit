# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 仅注入单字段为对象，另一字段保持字符串，测试是否绕过500获得200

## Params

```json
{"@action":"tool_compose","human_readable_thought":"仅注入单字段为对象，另一字段保持字符串，测试是否绕过500获得200","identifier":"nosql_single_field","next_movements":[{"content":"NoSQL单字段注入变体测试，绕过500获取认证态","id":"try_browser_or_session_forge","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"nosql_user_obj\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /login username为$ne对象,password为字符串,测试单字段注入\",\"depends_on\":[]},{\"call_id\":\"nosql_pass_obj\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /login username为字符串,password为$ne对象,测试反向单字段注入\",\"depends_on\":[]}]"}
```

