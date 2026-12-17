# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","js":"JSON.stringify({cookie: document.cookie, url: location.href, scripts: Array.from(document.scripts).map(function(s){return s.src||s.innerHTML.slice(0,80)})})","op":"eval","session":"xss-verify"},"identifier":"browser_open_check_cookie_flag"}
```

