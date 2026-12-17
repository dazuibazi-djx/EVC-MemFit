# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 

## Params

```json
{"@action":"tool_compose","identifier":"probe_robots_sitemap","next_movements":[{"id":"probe_robots_sitemap","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"probe_robots\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /robots.txt 检查是否存在源码泄露或敏感路径提示，基线Content-Length为3106/3188，若返回200且长度显著不同则记录\",\"depends_on\":[]},{\"call_id\":\"probe_sitemap\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /sitemap.xml 检查是否存在源码泄露或隐藏端点，基线Content-Length为3106/3188，若返回200且长度显著不同则记录\",\"depends_on\":[]}]"}
```

