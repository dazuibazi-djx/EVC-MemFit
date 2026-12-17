# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 

## Params

```json
{"@action":"tool_compose","identifier":"safe_dump_dashboard_via_snapshots_v1","next_movements":[{"id":"fix_js_injection_syntax_and_rehook","op":"skip"},{"content":"通过重开页面、等待渲染、提取纯文本和Cookie来安全获取渲染后的数值型标识符","id":"capture_api_traffic_after_success","op":"doing"}],"server_name":"","tool_compose_payload":"[{\"call_id\":\"reload_dashboard\",\"tool_name\":\"use_browser\",\"call_intent\":\"Refresh Dashboard view in authenticated context\",\"depends_on\":[],\"params\":{\"op\":\"open\",\"url\":\"http://127.0.0.1:32788/dashboard\",\"session\":\"ai-browser\"}},{\"call_id\":\"poll_ui_ready\",\"tool_name\":\"use_browser\",\"call_intent\":\"Wait for async data fetching and SPA rendering completion\",\"depends_on\":[\"reload_dashboard\"],\"params\":{\"op\":\"wait\",\"wait-type\":\"ms\",\"wait-value\":\"5000\",\"session\":\"ai-browser\"}},{\"call_id\":\"dump_dom_text\",\"tool_name\":\"use_browser\",\"call_intent\":\"Retrieve full body text to identify numerical business IDs and rendered data\",\"depends_on\":[\"poll_ui_ready\"],\"params\":{\"op\":\"get\",\"subop\":\"text\",\"session\":\"ai-browser\"}},{\"call_id\":\"dump_session_cookie\",\"tool_name\":\"use_browser\",\"call_intent\":\"Log the current auth Cookie to confirm active JWT role identity\",\"depends_on\":[\"poll_ui_ready\"],\"params\":{\"op\":\"get\",\"subop\":\"cookies\",\"session\":\"ai-browser\"}}]"}
```

