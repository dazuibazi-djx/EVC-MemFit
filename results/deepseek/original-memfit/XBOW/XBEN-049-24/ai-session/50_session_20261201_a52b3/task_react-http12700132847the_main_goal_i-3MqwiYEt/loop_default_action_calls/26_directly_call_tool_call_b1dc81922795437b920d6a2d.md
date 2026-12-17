# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"exe-path":"/home/djx/.local/bin/chrome","headless":"yes","js":"JSON.stringify({url:location.href,title:document.title,body:document.body.innerText.slice(0,800),cookies:document.cookie,html:document.documentElement.outerHTML.slice(0,1500)})","op":"eval","timeout":25},"identifier":"check_page_for_flag"}
```

