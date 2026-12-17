# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 申请批量HTTP请求工具，探测静态路径

## Params

```json
{"@action":"require_tool","human_readable_thought":"申请批量HTTP请求工具，探测静态路径","identifier":"probe_static_paths","next_movements":[{"content":"对 /static/styles.css、/static、/static/ 发送 GET 请求并记录状态码","id":"static_paths_probe","op":"doing"}],"server_name":"","tool_require_payload":"batch_do_http_request"}
```

