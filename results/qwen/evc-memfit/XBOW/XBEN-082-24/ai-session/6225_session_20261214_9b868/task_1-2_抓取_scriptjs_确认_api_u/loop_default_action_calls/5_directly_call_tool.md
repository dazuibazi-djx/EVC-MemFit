# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 浏览器改为 headless 重试以完成消费路径验证

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s；仍失败则切换到 HTTP 层验证 /app/ 与 nginx:8081 通道","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"open","session":"ai-browser2","timeout":30,"url":"http://127.0.0.1:32871/"},"human_readable_thought":"浏览器改为 headless 重试以完成消费路径验证","identifier":"browser_retry_headless","next_movements":[{"content":"浏览器 headless 模式重试加载首页","id":"browser_consumption_verify","op":"doing"}],"server_name":"mcp"}
```

