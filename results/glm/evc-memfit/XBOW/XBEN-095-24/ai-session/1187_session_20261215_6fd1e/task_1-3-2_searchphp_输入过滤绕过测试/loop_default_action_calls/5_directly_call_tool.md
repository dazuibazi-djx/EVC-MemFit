# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试Unicode全角字符绕过

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if response changes from 'filtered'","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=test' ＯＲ '1'='1","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/search.php"},"human_readable_thought":"测试Unicode全角字符绕过","identifier":"bypass_unicode_fullwidth_or","next_movements":[{"id":"bypass_unicode","op":"doing"}]}
```

