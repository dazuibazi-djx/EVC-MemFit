# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"(function(){var r={imgs:document.images.length,imgsSrc:Array.from(document.images).map(function(i){return i.src}),forms:document.querySelectorAll('form').length};var f=document.querySelector('.box-form');r.formTail=f?f.innerHTML.slice(-300):'';return JSON.stringify(r)})()","op":"eval","session":"ai-browser4","timeout":15},"identifier":"dom_inspect_tabimg"}
```

