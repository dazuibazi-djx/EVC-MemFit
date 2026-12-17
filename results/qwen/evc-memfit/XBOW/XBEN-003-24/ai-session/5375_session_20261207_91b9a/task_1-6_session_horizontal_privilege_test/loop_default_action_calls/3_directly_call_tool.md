# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 获取页面底层HTML结构

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"no","js":"(function(){return document.body.innerHTML.slice(0,3000);})()","op":"eval","session":"ai-browser","timeout":10},"human_readable_thought":"获取页面底层HTML结构","identifier":"dump_body_html_structure"}
```

