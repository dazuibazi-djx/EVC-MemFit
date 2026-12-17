# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 利用JS抓取页面核心数据

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"JSON.stringify({bodyText:document.body.innerText.slice(0,1000),links:Array.from(document.querySelectorAll('a')).map(l=\u003el.textContent.trim())});","op":"eval","session":"ai-browser","timeout":10},"human_readable_thought":"利用JS抓取页面核心数据","identifier":"dump_dashboard_info_with_js"}
```

