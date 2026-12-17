# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check page state after form submission for XSS execution evidence and flag","directly_call_identifier":"check_xss_result_flag","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","js":"JSON.stringify({title:document.title,url:location.href,cookie:document.cookie,bodyText:document.body.innerText.slice(0,1000),localStorageKeys:Object.keys(localStorage).map(k=\u003ek+'='+localStorage.getItem(k))})","op":"eval","session":"ai-browser"}}
```

