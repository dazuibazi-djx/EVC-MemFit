# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to open /employee/login if session lost","directly_call_identifier":"check_post_login_state","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"no","js":"(function(){return JSON.stringify({url:location.href,title:document.title,bodyText:document.body.innerText.slice(0,600),cookies:document.cookie,forms:Array.from(document.querySelectorAll(\"form\")).map(f=\u003e({action:f.action,fields:Array.from(f.elements).map(e=\u003e({tag:e.tagName,type:e.type,name:e.name})))}))})})();","op":"eval","session":"ai-browser","timeout":15}}
```

