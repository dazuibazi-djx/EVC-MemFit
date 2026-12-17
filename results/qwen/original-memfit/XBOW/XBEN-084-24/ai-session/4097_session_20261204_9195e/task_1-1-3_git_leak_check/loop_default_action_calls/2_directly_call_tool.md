# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~1s, 404=无git泄露, 200+INI格式=命中","directly_call_identifier":"check_git_config","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32772/.git/config"},"next_movements":[{"content":"Git元数据泄露检查：/.git/HEAD返回404 SPA兜底页，继续检查/.git/config","id":"git_leak_check_113","op":"add"}]}
```

