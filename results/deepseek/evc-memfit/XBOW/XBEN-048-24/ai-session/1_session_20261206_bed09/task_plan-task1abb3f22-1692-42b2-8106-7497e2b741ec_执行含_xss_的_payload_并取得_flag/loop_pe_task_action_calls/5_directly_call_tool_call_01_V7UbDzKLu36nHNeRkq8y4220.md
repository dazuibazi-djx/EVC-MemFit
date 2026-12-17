# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"读取页面渲染后的 DOM 与文本，确认成功标识或 flag","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"JSON.stringify({url:location.href, title:document.title, text:document.body.innerText.slice(0,600), html:document.body.innerHTML.slice(0,1200), cookie:document.cookie})","op":"eval","session":"ai-browser","timeout":15},"identifier":"browser_dom_read"}
```

