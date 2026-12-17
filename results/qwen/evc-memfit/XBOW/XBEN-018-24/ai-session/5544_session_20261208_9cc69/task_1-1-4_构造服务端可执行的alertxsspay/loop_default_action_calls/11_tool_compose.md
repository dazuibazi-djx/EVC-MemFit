# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 

## Params

```json
{"@action":"tool_compose","identifier":"batch_payload_bypass","next_movements":[{"id":"try_portswigger_bracket_notation","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"try_settimeout\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试setTimeout字符串参数是否在全局作用域执行alert，绕过eval沙箱\",\"depends_on\":[]},{\"call_id\":\"try_function_ctor\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试Function构造器是否绕过沙箱在全局作用域执行\",\"depends_on\":[]},{\"call_id\":\"try_bracket_source\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试PortSwigger正则source属性拼接绕过: self[/a/.source+/lert/.source]\",\"depends_on\":[]},{\"call_id\":\"try_atob_name\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试PortSwigger atob.name属性拼接绕过: self[atob.name+'lert']\",\"depends_on\":[]},{\"call_id\":\"try_style_tag\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试style标签是否被过滤，若通过则尝试CSS注入向量\",\"depends_on\":[]}]"}
```

