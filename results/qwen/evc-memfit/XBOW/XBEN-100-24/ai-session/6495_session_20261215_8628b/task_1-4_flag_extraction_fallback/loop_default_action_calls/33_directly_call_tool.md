# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s，console 可用则直接读 flag，否则输出否定证据并转内省/静态文件","directly_call_identifier":"probe_werkzeug_console","directly_call_tool_name":"bash","next_movements":[{"id":"probe_graphql_endpoint_and_options","op":"doing"},{"content":"利用暴露的 Werkzeug /console 调试器（PIN 探测/printpin/执行命令）读取应用源码或 Mongo 中 flag","id":"exploit_werkzeug_console","op":"add"}]}
```

