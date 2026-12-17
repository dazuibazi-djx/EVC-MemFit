# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 修复浏览器 Eval 注入链路，部署 XHR 监控脚本抓取业务流量

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"op":"eval","session":"ai-browser","timeout":15},"expectations":"~5s, force stop if \u003e15s","human_readable_thought":"修复浏览器 Eval 注入链路，部署 XHR 监控脚本抓取业务流量","identifier":"inject_xhr_monitoring_js_v1","next_movements":[{"content":"通过 JS Hook 劫持 XHR 与 Fetch，强制拦截 Dashboard 初始加载阶段的异步请求并落档真实 API 路径","id":"intercept_dashboard_traffic_13","op":"doing"}]}
```

