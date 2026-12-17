# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"确认浏览器已完好加载页面，检查注入标签是否成为真实 DOM 节点","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"JSON.stringify({url:location.href, title:document.title, svgTags:document.querySelectorAll('svg').length, inputValue:(document.querySelector('input[name=name]')||{}).value, hasDialogHandler: typeof window.__alerts, bodyText:document.body.innerText.slice(0,200)})","op":"eval","session":"xss-A","timeout":20},"identifier":"browser_check_dom"}
```

