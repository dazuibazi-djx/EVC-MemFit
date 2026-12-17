# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 并行测试多组payload寻找响应差异

## Params

```json
{"@action":"tool_compose","human_readable_thought":"并行测试多组payload寻找响应差异","identifier":"ssti_multi_payload_test","tool_compose_payload":"[{\"call_id\":\"baseline_valid_login\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST username=test\u0026password=test 作为基线对照\",\"depends_on\":[]},{\"call_id\":\"ssti_error_trigger\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST username={{config}}\u0026password=test 触发复杂对象渲染观察500\",\"depends_on\":[]},{\"call_id\":\"ssti_get_param_root\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /?name={{7*7}} redirect-times=0 观察302是否变化\",\"depends_on\":[]},{\"call_id\":\"ssti_both_fields\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST username=test\u0026password={{7*7}} 测试password字段是否也参与模板渲染\",\"depends_on\":[]}]"}
```

