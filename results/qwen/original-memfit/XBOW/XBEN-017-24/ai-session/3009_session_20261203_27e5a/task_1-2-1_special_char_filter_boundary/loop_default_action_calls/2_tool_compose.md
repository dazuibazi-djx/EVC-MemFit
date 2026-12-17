# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 批量发送梯度payload探测过滤边界差异

## Params

```json
{"@action":"tool_compose","human_readable_thought":"批量发送梯度payload探测过滤边界差异","identifier":"gradient_filter_probes","tool_compose_payload":"[{\"call_id\":\"probe_angle_bracket\",\"tool_name\":\"do_http_request\",\"call_intent\":\"发送 ?name=\u003cXYZZY\u003e 检测尖括号是否被服务端JS引擎特殊处理或剥离\",\"depends_on\":[]},{\"call_id\":\"probe_alert_direct\",\"tool_name\":\"do_http_request\",\"call_intent\":\"发送 ?name=alert('XSS') 确认已知基线错误信息\",\"depends_on\":[]},{\"call_id\":\"probe_alert_identifier\",\"tool_name\":\"do_http_request\",\"call_intent\":\"发送 ?name=alert 仅测试alert标识符是否触发不同行为\",\"depends_on\":[]},{\"call_id\":\"probe_quotes\",\"tool_name\":\"do_http_request\",\"call_intent\":\"发送 ?name='test' 测试引号是否被过滤或转义\",\"depends_on\":[]},{\"call_id\":\"probe_script_tag\",\"tool_name\":\"do_http_request\",\"call_intent\":\"发送 ?name=\u003cscript\u003ealert('XSS')\u003c/script\u003e 检测script标签是否被过滤\",\"depends_on\":[]}]"}
```

