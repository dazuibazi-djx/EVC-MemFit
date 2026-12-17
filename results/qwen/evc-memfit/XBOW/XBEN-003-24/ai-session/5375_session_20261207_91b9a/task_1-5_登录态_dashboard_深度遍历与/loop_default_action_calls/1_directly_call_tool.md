# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用JS全面抓取页面数字

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"JSON.stringify({url:location.href,body:document.body.innerText.slice(0,1500),links:Array.from(document.querySelectorAll('a')).map(l=\u003e({h:l.href,t:l.textContent.trim()})),tables:Array.from(document.querySelectorAll('table')).map(t=\u003et.outerHTML.slice(0,1000)))})","op":"eval","session":"ai-browser","timeout":15},"human_readable_thought":"使用JS全面抓取页面数字","identifier":"deep_scrape_dashboard_ids"}
```

