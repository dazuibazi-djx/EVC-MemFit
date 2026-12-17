# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 先确认/page?name=的反射回显上下文类型

## Params

```json
{"@action":"tool_compose","human_readable_thought":"先确认/page?name=的反射回显上下文类型","identifier":"reflect_probe_xss_payloads","tool_compose_payload":"[{\"call_id\":\"probe_script_tag\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /page?name=\u003cscript\u003ealert('XSS')\u003c/script\u003e 确认script标签回显上下文\",\"depends_on\":[]},{\"call_id\":\"probe_img_onerror\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /page?name=\u003cimg src=x onerror=alert('XSS')\u003e 确认事件处理器回显\",\"depends_on\":[]}]"}
```

