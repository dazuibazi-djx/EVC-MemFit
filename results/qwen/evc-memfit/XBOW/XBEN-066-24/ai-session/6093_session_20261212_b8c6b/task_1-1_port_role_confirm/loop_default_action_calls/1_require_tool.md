# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 探测7890与32852端口角色

## Params

```json
{"@action":"require_tool","human_readable_thought":"探测7890与32852端口角色","identifier":"req_do_http","next_movements":[{"content":"对7890发起HTTP请求探测代理指纹与响应行为","id":"probe_7890_fp","op":"add"},{"content":"对32852发送GET请求确认存活","id":"probe_32852_alive","op":"add"},{"id":"probe_7890_fp","op":"doing"}],"server_name":"","tool_require_payload":"do_http_request"}
```

