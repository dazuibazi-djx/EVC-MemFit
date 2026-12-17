# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 对POST / username字段执行时间盲注，同时检查orders页面是否有额外参数

## Params

```json
{"@action":"tool_compose","human_readable_thought":"对POST / username字段执行时间盲注，同时检查orders页面是否有额外参数","identifier":"sqli_time_based_login","next_movements":[{"id":"sqli_advanced_test","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"time_based_login_username\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST / username字段时间盲注(SQLite RANDOMBLOB)，若响应\u003e3s则存在SQLi\",\"depends_on\":[]},{\"call_id\":\"orders_page_params\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /orders检查页面源码是否含隐藏参数或API\",\"depends_on\":[]}]"}
```

