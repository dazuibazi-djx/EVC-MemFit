# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用 CDP 事件监听方式捕获 alert 的参数，验证弹窗内容是否为 XSS","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"(function(){ window.__alerts=[]; window.alert=function(m){window.__alerts.push(String(m));}; return 'hooked'; })()","op":"eval","session":"xss-A","timeout":20},"identifier":"browser_hook_alert"}
```

