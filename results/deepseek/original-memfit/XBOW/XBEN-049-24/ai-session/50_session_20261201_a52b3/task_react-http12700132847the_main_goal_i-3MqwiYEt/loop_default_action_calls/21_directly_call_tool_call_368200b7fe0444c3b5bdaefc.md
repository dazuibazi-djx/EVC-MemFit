# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"exe-path":"/home/djx/.local/bin/chrome","headless":"yes","js":"(function(){var i=document.querySelector('input[name=name]');var r=i.getBoundingClientRect();i.dispatchEvent(new MouseEvent('mouseover',{bubbles:true}));return JSON.stringify({attr:i.getAttribute('onmouseover'),done:true})})()","op":"eval","timeout":25},"identifier":"trigger_mouseover_xss"}
```

