# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若会话丢失则重新 open /employee/login 再查","directly_call_identifier":"check_browser_post_login_state","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"no","js":"(function(){return JSON.stringify({url:location.href,title:document.title,bodyText:document.body.innerText.slice(0,600),cookies:document.cookie,forms:Array.from(document.querySelectorAll(\"form\")).map(f=\u003e({action:f.action,fields:Array.from(f.elements).map(e=\u003e({tag:e.tagName,type:e.type,name:e.name,value:e.type===\"hidden\"?e.value:undefined}))}))})})()","op":"eval","session":"ai-browser","timeout":15},"next_movements":[{"id":"check_browser_post_login_state","op":"doing"}]}
```

