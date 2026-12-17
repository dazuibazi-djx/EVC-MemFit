# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 返回脚本/cookie/存储清单; 无JS无存储则记录否定并渲染index与search页","directly_call_identifier":"browser_login_storage_eval","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"no","js":"JSON.stringify({scripts:Array.from(document.scripts).map(function(s){return s.src||s.textContent.slice(0,2000);}),cookie:document.cookie,localStorage:JSON.stringify(window.localStorage),sessionStorage:JSON.stringify(window.sessionStorage),htmlLen:document.documentElement.outerHTML.length,comments:(document.documentElement.outerHTML.match(/\u003c!--[\\s\\S]*?--\u003e/g)||[])});","op":"eval","session":"audit17","timeout":30},"next_movements":[{"id":"browser_audit_storage_eval","op":"doing"}]}
```

