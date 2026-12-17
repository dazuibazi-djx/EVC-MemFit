# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 测试下划线/点/方括号/减号/属性访问链是否被过滤

## Params

```json
{"@action":"tool_compose","human_readable_thought":"测试下划线/点/方括号/减号/属性访问链是否被过滤","identifier":"char_filter_batch2","next_movements":[{"id":"char_batch_test","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"test_underscore_char\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /amortization?term=6_0 测试下划线是否被过滤(400=被过滤,200/500=放行)\",\"depends_on\":[]},{\"call_id\":\"test_dot_char\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /amortization?term=6.0 测试小数点是否被过滤\",\"depends_on\":[]},{\"call_id\":\"test_bracket_char\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /amortization?term=[6][0] 测试方括号是否被过滤\",\"depends_on\":[]},{\"call_id\":\"test_minus_char\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /amortization?term=60-0 测试减号是否被过滤\",\"depends_on\":[]},{\"call_id\":\"test_dot_attr\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /amortization?term=(1).__class__.__name__|length 测试点号属性访问链\",\"depends_on\":[]}]"}
```

