# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","show-request":"yes","timeout":10},"expectations":"~2s, 响应回显 flag.txt 原文; 失败则改绝对路径 /app/flag.txt 或换 ENV/eval 读取","identifier":"read_flag_txt_via_packet","next_movements":[{"id":"locate_flag_via_erb","op":"doing"}]}
```

