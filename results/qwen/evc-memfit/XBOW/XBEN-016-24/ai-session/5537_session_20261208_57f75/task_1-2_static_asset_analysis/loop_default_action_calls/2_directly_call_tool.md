# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 检查/static路径下的xss13.css是否可达

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, check if /static/css/xss/xss13.css is reachable","directly_call_identifier":"fetch_xss13_css_static_path","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32799/static/css/xss/xss13.css"},"human_readable_thought":"检查/static路径下的xss13.css是否可达","next_movements":[],"server_name":"yakit"}
```

