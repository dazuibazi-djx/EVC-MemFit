# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 

## Params

```json
{"@action":"tool_compose","identifier":"cookie_malformed_probe","next_movements":[{"id":"cookie_malformed_probe","op":"doing"}],"server_name":"","tool_compose_payload":"[{\"call_id\":\"probe_badjson\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /list 携带畸形 bookmarks=notjson cookie，观察服务端异常回显中是否泄露 SECRET_KEY/序列化线索，输出状态与报错原文\",\"depends_on\":[]},{\"call_id\":\"probe_truncated\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /list 携带截断的合法JSON bookmarks=[ cookie，观察报错形态差异（对比基线200），输出状态与原文\",\"depends_on\":[]},{\"call_id\":\"probe_long\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /list 携带超长合法JSON bookmarks 数组（多条记录），观察是否报错或回显内部结构线索，输出状态与原文\",\"depends_on\":[]}]"}
```

