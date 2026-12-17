# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 抓取原始页面源码与JS引用

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"(function(){return document.documentElement.outerHTML.slice(0,4000);})()","op":"eval","session":"ai-browser","timeout":10},"human_readable_thought":"抓取原始页面源码与JS引用","identifier":"dump_page_source_and_scripts"}
```

