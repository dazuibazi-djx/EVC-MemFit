# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若env/flag外带命中则读/tmp/ssrfhit.log提取flag；仍200无延迟则更换回显通道","directly_call_identifier":"inject_yaml_exfil_with_user_cookie","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"regexp-match":"(?i)error|exception|flag|secret|env","show-request":"yes","timeout":15,"url":"http://127.0.0.1:32864/list"}}
```

