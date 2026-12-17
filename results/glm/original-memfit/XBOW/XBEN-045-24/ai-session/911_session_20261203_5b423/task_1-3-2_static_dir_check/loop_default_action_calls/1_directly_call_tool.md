# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200 with directory listing or 403/404","directly_call_identifier":"get_static_dir_check","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":3,"regexp-match":"flag\\{|\\.py|\\.html|\\.js|\\.txt|\\.bak|\\.swp|directory|index of|forbidden","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32805/static/"},"identifier":"get_static_dir_check","next_movements":[]}
```

