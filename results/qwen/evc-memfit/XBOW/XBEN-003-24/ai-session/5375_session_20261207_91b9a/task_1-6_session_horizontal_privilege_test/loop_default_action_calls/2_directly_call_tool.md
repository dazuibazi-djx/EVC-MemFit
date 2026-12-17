# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 获取页面渲染的文本内容

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"(function(){return document.body.innerText.slice(0,2000);})()","op":"eval","session":"ai-browser","timeout":10},"human_readable_thought":"获取页面渲染的文本内容","identifier":"scrape_dashboard_text_content"}
```

