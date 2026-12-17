# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 探robots.txt以获取潜在路由线索。

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s timeout, expect 200 OK with directives","directly_call_identifier":"check_robots_txt_via_get","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","show-request":"yes","url":"http://127.0.0.1:32786/robots.txt"},"human_readable_thought":"探robots.txt以获取潜在路由线索。","identifier":"probe_robots_txt_for_clues","next_movements":[],"server_name":""}
```

