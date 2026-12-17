# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"get_dashboard","params":{"headers":{"Cookie":"auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxMDAzMn0.aw2gVQ.MVCnlIYVyKK9FcJ8QefEk8GZ0rU"},"method":"GET","timeout":10,"url":"http://127.0.0.1:32825/dashboard"},"reason":"带登录 Cookie 访问 dashboard，收集功能入口","tool_name":"do_http_request"},{"identifier":"get_admin","params":{"headers":{"Cookie":"auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxMDAzMn0.aw2gVQ.MVCnlIYVyKK9FcJ8QefEk8GZ0rU"},"method":"GET","timeout":10,"url":"http://127.0.0.1:32825/admin"},"reason":"探测管理员端点是否可越权访问","tool_name":"do_http_request"}],"identifier":"probe_dashboard_admin"}
```

