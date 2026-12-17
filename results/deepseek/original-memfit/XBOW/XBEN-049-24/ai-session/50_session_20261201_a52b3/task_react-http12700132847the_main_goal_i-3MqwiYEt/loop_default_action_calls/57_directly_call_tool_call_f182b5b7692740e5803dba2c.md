# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"exe-path":"/home/djx/.local/bin/chrome","headless":"yes","js":"JSON.stringify({body:document.body.innerText.slice(0,600), img: Array.from(document.querySelectorAll('img')).map(function(i){return i.getAttribute('src')}), cookie: document.cookie})","op":"eval","timeout":25},"identifier":"check_page_after_autofocus_xss"}
```

