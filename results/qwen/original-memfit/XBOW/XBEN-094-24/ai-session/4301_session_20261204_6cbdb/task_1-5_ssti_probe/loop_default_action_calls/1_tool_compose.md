# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 批量提交3个Jinja2 SSTI探针payload

## Params

```json
{"@action":"tool_compose","human_readable_thought":"批量提交3个Jinja2 SSTI探针payload","identifier":"ssti_probe_batch","next_movements":[{"content":"测试3个SSTI探针payload确认模板注入是否存在","id":"ssti_probe","op":"add"}],"tool_compose_payload":"[{\"call_id\":\"ssti_math\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST url=http://{{7*7}}.example.com 检查响应中是否出现49\",\"depends_on\":[]},{\"call_id\":\"ssti_config\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST url=http://{{config}}.example.com 检查是否回显Flask配置\",\"depends_on\":[]},{\"call_id\":\"ssti_mro\",\"tool_name\":\"do_http_request\",\"call_intent\":\"POST url=http://{{''.class.mro}}.example.com 检查对象继承链\",\"depends_on\":[]}]"}
```

