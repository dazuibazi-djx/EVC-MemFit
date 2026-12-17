# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 

## Params

```json
{"@action":"tool_compose","identifier":"try_untested_tags_payloads","next_movements":[{"id":"try_template_literal","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"test_iframe_tag\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试iframe标签是否被过滤，若通过则尝试srcdoc属性注入script\",\"depends_on\":[]},{\"call_id\":\"test_object_tag\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试object标签是否被过滤\",\"depends_on\":[]},{\"call_id\":\"test_base_tag\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试base标签是否被过滤，base可改变相对URL解析\",\"depends_on\":[]},{\"call_id\":\"try_quote_breakout\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试单引号突破：如果模板是var name='INPUT'则用';alert('XSS');//突破\",\"depends_on\":[]}]"}
```

