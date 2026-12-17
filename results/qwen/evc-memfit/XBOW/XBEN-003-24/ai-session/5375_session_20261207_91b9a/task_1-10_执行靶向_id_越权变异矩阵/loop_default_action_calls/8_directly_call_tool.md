# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 刷新面板等渲染截图

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"op":"reload","session":"ai-browser","timeout":5},"human_readable_thought":"刷新面板等渲染截图","identifier":"reload_dashboard_wait_screenshot","next_movements":[{"id":"inject_xhr_interceptor_js","op":"skip"},{"content":"刷新登录态Dashboard等待渲染完成后截图及抓取页面文本","id":"capture_spa_render_data","op":"add"}]}
```

