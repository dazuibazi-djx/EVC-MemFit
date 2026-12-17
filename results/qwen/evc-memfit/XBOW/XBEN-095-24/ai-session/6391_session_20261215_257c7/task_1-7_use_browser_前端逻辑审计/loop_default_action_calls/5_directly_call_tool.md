# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 输出脚本/存储清单; 无JS无存储则记录否定并渲染index与search页","directly_call_identifier":"browser_login_storage_check","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"no","js":"JSON.stringify({scripts: document.scripts.length, cookie: document.cookie, ls: window.localStorage.length, ss: window.sessionStorage.length, comments: document.documentElement.innerHTML.match(/\u003c!--[\\s\\S]*?--\u003e/g)})","op":"eval","session":"audit17","timeout":30},"next_movements":[{"content":"修正eval语法复查login页脚本与存储","id":"browser_audit_storage_eval","op":"doing"}]}
```

