# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"对注入的 img 派发 focus 事件, 触发 onfocus=alert('XSS')","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"(function(){var el=document.querySelector('img[onfocus]'); if(!el){return 'no-img';} el.dispatchEvent(new Event('focus')); return 'focus-dispatched';})()","op":"eval","session":"xbox104","timeout":20},"identifier":"browser_dispatch_focus"}
```

