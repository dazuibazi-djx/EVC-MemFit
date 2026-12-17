# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 并行探测多个SSTI触发路径，找到模板实际求值的入口

## Params

```json
{"@action":"tool_compose","human_readable_thought":"并行探测多个SSTI触发路径，找到模板实际求值的入口","identifier":"probe_ssti_vectors","next_movements":[{"content":"测试布尔侧信道：找到模板实际求值的入口并验证true/false可区分","id":"bool_channel_test","op":"add"},{"content":"","id":"bool_channel_test","op":"doing"}],"server_name":"yakit","tool_compose_payload":"[{\"call_id\":\"amortization_normal\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /amortization?term=60 观察正常响应结构，确认term值是否经过模板渲染\",\"depends_on\":[]},{\"call_id\":\"login_malformed_jinja\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST /login username={{7*7 触发Jinja2语法错误，观察是否返回500证明内部模板处理\",\"depends_on\":[]},{\"call_id\":\"amortization_encoded\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /amortization?term=%7B%7B7*7%7D%7D 尝试URL编码绕过字符过滤\",\"depends_on\":[]}]"}
```

