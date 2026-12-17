# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"exe-path":"/home/djx/.local/bin/chrome","headless":"yes","js":"(function(){var r={};r.img=document.querySelectorAll('img[src*=cookies]').length;r.imgs=Array.from(document.querySelectorAll('img')).map(function(i){return i.getAttribute('src')});return JSON.stringify(r)})()","op":"eval","timeout":25},"identifier":"check_success_triangle_present"}
```

