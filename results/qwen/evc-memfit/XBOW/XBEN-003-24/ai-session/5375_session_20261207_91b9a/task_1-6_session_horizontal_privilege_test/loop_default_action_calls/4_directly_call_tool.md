# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 分析脚本标签寻找ID

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"(function(){return JSON.stringify({scripts:Array.from(document.querySelectorAll('script')).map(s=\u003es.textContent).filter(t=\u003et.length\u003e50\u0026\u0026t.includes('id')),html:document.body.innerHTML.slice(0,3000)})})()","op":"eval","session":"ai-browser","timeout":10},"human_readable_thought":"分析脚本标签寻找ID","identifier":"analyze_frontend_scripts_for_apis"}
```

