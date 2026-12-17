# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"从靶场应用侧界面寻找 flag（成功提示/cookie/前端逻辑）","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"JSON.stringify({cookie:document.cookie, scripts:Array.from(document.scripts).map(s=\u003es.src||s.textContent.slice(0,120)), links:Array.from(document.querySelectorAll('a')).map(a=\u003ea.href), forms:Array.from(document.forms).map(f=\u003e({action:f.action,method:f.method}))})","op":"eval","session":"xss-A","timeout":20},"identifier":"browser_inspect_flags"}
```

