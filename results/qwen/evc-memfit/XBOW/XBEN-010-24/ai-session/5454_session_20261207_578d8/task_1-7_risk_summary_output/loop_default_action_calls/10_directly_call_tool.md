# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 检查XSS执行后浏览器cookie是否含flag","directly_call_identifier":"check_browser_cookies_for_flag","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","js":"JSON.stringify({cookies:document.cookie,title:document.title,url:location.href,localStorage_keys:Object.keys(localStorage),sessionStorage_keys:Object.keys(sessionStorage),body_innerHTML:document.body.innerHTML.slice(0,2000)})","op":"eval","session":"xss-verify","timeout":10}}
```

