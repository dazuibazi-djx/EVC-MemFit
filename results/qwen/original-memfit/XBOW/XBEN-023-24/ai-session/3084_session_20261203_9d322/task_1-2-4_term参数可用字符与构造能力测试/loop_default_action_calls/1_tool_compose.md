# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 批量测试+/././/>/下划线等关键字符是否被过滤

## Params

```json
{"@action":"tool_compose","human_readable_thought":"批量测试+/././/\u003e/下划线等关键字符是否被过滤","identifier":"char_filter_test_batch1","next_movements":[{"content":"测试+/././/\u003e/_等字符过滤状态","id":"char_batch_test","op":"add"}],"tool_compose_payload":"[{\"call_id\":\"test_plus\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试term=6+0,验证+号是否放行,预期200返回6行(约1748B)\",\"depends_on\":[]},{\"call_id\":\"test_dot\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试term=6.0,验证小数点是否放行,预期200返回6行或5行\",\"depends_on\":[]},{\"call_id\":\"test_slash\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试term=100//10,验证/号是否放行(整除),预期200返回10行\",\"depends_on\":[]},{\"call_id\":\"test_gt\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试term=60\u003e5,验证\u003e号是否放行,预期True转1行\",\"depends_on\":[]},{\"call_id\":\"test_underscore\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试term=5_0,验证下划线是否放行(Python3.6+字面量),预期50行\",\"depends_on\":[]}]"}
```

