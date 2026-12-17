# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"JSON.stringify({url: location.href, scriptSrc: Array.from(document.scripts).map(s=\u003es.textContent), renderedText: document.body.innerText.replace(/\\n+/g,' | ').slice(0,300)})","op":"eval","session":"xss33080","timeout":30},"identifier":"dom_render_compare"}
```

