# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 分层测试过滤规则，确认标签/关键字过滤边界

## Params

```json
{"@action":"tool_compose","human_readable_thought":"分层测试过滤规则，确认标签/关键字过滤边界","identifier":"xss_filter_bypass_probe","tool_compose_payload":"[{\"call_id\":\"probe_script_tag\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试\u003cscript\u003e标签是否被过滤：GET /page?name=\u003cscript\u003ealert('XSS')\u003c/script\u003e 观察响应中script标签是否被删除/替换/原样保留\",\"depends_on\":[]},{\"call_id\":\"probe_onerror_tag\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试\u003cimg onerror\u003e是否被过滤：GET /page?name=\u003cimg src=x onerror=alert('XSS')\u003e 观察响应\",\"depends_on\":[]},{\"call_id\":\"probe_quote_escape\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试引号转义：GET /page?name=';alert(\\\"XSS\\\");' 观察响应变化\",\"depends_on\":[]},{\"call_id\":\"probe_scriptrt\",\"tool_name\":\"do_http_request\",\"call_intent\":\"测试\u003cscrip标签是否被过滤\",\"depends_on\":[]}]"}
```

