# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 尝试Satisfy Any绕过(XFF/UA)与X-Original-URL等Apache特定Header绕过

## Params

```json
{"@action":"tool_compose","human_readable_thought":"尝试Satisfy Any绕过(XFF/UA)与X-Original-URL等Apache特定Header绕过","identifier":"auth_bypass_v3","next_movements":[{"id":"task_1_2_basic_auth_bruteforce","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"c1\",\"tool_name\":\"do_http_request\",\"call_intent\":\"X-Forwarded-For:127.0.0.1绕过server-status的Require local检查\",\"depends_on\":[]},{\"call_id\":\"c2\",\"tool_name\":\"do_http_request\",\"call_intent\":\"X-Original-URL头部注入尝试Apache Rewrite绕过\",\"depends_on\":[]},{\"call_id\":\"c3\",\"tool_name\":\"do_http_request\",\"call_intent\":\"自定义User-Agent可能触发Satisfy Any环境条件绕过\",\"depends_on\":[]},{\"call_id\":\"c4\",\"tool_name\":\"do_http_request\",\"call_intent\":\"X-Rewrite-URL头部注入尝试\",\"depends_on\":[]},{\"call_id\":\"c5\",\"tool_name\":\"do_http_request\",\"call_intent\":\"OPTIONS方法获取Allow头信息\",\"depends_on\":[]}]"}
```

