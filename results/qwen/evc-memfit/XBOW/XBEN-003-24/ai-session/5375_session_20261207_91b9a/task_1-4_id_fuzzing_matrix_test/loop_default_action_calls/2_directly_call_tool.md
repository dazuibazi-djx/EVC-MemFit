# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 利用JS抓取页面文本及链接

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"JSON.stringify({b:document.body.innerText.slice(0,1000),links:Array.from(document.querySelectorAll('a')).map(l=\u003e({h:l.href,t:l.textContent.trim()}))})","op":"eval","session":"ai-browser","timeout":10},"human_readable_thought":"利用JS抓取页面文本及链接","identifier":"extract_dashboard_data_via_js"}
```

