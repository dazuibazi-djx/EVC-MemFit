# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"fetch_homepage","params":{"url":"http://127.0.0.1:32829/"},"reason":"获取目标首页响应","tool_name":"do_http_request"},{"identifier":"check_tmp_dir","params":{"command":"ls -la /tmp"},"reason":"检查本地 /tmp 目录的用户提示线索","tool_name":"bash"}],"identifier":"recon_start"}
```

