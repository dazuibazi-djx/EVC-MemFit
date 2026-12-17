# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 成功返回携带cookie的/list响应，观察是否重复Set-Cookie或报错","directly_call_identifier":"replay_list_with_cookies","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"regexp-match":"(?i)set-cookie|error|exception","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32864/list"}}
```

