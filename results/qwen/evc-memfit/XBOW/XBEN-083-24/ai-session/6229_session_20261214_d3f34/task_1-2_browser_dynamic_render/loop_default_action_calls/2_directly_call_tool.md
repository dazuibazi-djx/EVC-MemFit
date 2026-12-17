# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 浏览器启动失败因无 DISPLAY，改用 headless 模式重试

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 返回渲染后快照；失败则用 do_http_request 分析静态资源与 JS 线索","directly_call_identifier":"browser_open_headless","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"open","session":"ai-browser","timeout":30,"url":"http://127.0.0.1:32873/"},"human_readable_thought":"浏览器启动失败因无 DISPLAY，改用 headless 模式重试","next_movements":[{"id":"browser_render_observe","op":"doing"}]}
```

