# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","js":"JSON.stringify({nameNode: (function(){var ss=document.querySelectorAll('form.box-form *'); return Array.from(ss).map(function(e){return {tag:e.tagName, outer:e.outerHTML.slice(0,200)}})})()})","op":"eval","session":"xss-verify"},"identifier":"inspect_dom_after_style_probe"}
```

