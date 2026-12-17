# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, force stop if \u003e15s","directly_call_identifier":"load_dashboard_with_hooks_v1","directly_call_tool_name":"use_browser","directly_call_tool_params":{"op":"open","session":"ai-browser","timeout":15,"url":"http://127.0.0.1:32788/dashboard"},"identifier":"load_dashboard_with_hooks_v1","next_movements":[{"content":"通过 Eval 注入极简网络监听脚本抓取 Dashboard 初始加载的 XHR 报文","id":"extract_traffic_via_eval","op":"done"},{"content":"分析浏览器控制台或全局变量中的捕获报文以提取真实API与ID","id":"verify_captured_api_traffic","op":"doing"}]}
```

