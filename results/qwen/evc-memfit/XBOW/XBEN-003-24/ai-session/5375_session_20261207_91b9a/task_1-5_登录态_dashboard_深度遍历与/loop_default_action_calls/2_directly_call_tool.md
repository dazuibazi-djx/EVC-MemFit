# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 调用JS全面提取隐藏数据

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"JSON.stringify({url:location.href,body:document.body.innerText.slice(0,2000),links:Array.from(document.querySelectorAll('a')).map(l=\u003e({h:l.href,text:l.textContent.trim()})).slice(0,20),tables:Array.from(document.querySelectorAll('table')).map(t=\u003et.outerHTML.slice(0,1000)))})","op":"eval","session":"ai-browser","timeout":15},"human_readable_thought":"调用JS全面提取隐藏数据","identifier":"dom_scrape_with_safe_js"}
```

