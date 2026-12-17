# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"读取通过原生 alert 触发的弹窗消息全文（卸载 hook 后重新触发）","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"JSON.stringify({native: (function(){try{return window.alert.toString().slice(0,80)}catch(e){return 'err'}})(), queue: window.__alerts})","op":"eval","session":"xss-A","timeout":20},"identifier":"browser_read_hook_queue"}
```

