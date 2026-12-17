# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 用本地HTTP监听验证/list是否对书签url发起状态检查SSRF

## Params

```json
{"@action":"tool_compose","human_readable_thought":"用本地HTTP监听验证/list是否对书签url发起状态检查SSRF","identifier":"ssrf_status_check_probe","next_movements":[{"content":"SSRF回连验证：本地监听+http书签探测check the status功能是否发起服务端请求","id":"ssrf_environ_read","op":"doing"},{"content":"SSTI已验证为否定结论（Jinja2自动转义，payload原样输出），关闭","id":"ssti_name_probe","op":"done"}],"tool_compose_payload":"[{\"call_id\":\"start_listener\",\"tool_name\":\"bash\",\"call_intent\":\"后台启动python http.server于127.0.0.1:57631并记录访问日志到/tmp/ssrfhit.log，输出确认监听启动\",\"depends_on\":[]},{\"call_id\":\"list_ssrf_trigger\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /list 携带 bookmarks=[{name:ssrf,url:http://127.0.0.1:57631/hit}] 的base64(JSON) cookie，若服务端check the status发起请求则监听命中，观察响应状态与时间\",\"depends_on\":[\"start_listener\"]},{\"call_id\":\"check_hit\",\"tool_name\":\"bash\",\"call_intent\":\"cat /tmp/ssrfhit.log 判断服务端是否发起SSRF回连，命中即确认SSRF原语，可进一步用file/gopher读/proc/self/environ\",\"depends_on\":[\"list_ssrf_trigger\"]}]"}
```

