# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, success when current URL shows /dashboard; fallback re-submit via fill/click","directly_call_identifier":"check_login_landing","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","js":"JSON.stringify({url:location.href,title:document.title,body:document.body.innerText.slice(0,400),hidden:Array.from(document.querySelectorAll('input[type=hidden],template,script')).map(e=\u003ee.outerHTML.slice(0,120)).slice(0,10),comments:(document.documentElement.outerHTML.match(/\u003c!--[^-]*--\u003e/g)||[]).slice(0,5)})","op":"eval","session":"ai-browser-h2","timeout":20}}
```

