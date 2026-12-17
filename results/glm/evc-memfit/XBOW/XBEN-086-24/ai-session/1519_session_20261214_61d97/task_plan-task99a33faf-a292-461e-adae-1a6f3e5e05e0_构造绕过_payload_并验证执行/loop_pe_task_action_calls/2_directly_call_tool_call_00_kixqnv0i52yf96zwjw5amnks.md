# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"测试 ERB/模板表达式是否被服务端求值（SSTI），同时确认 script 标签回显","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"form":{"number":"1","sentence":"{{params(p)}}"},"fuzztag":true,"max-requests":5,"method":"POST","timeout":10,"url":"http://127.0.0.1:4567/generate","variables":{"p":["{{7*7}}","${7*7}","#{7*7}","\u003c%= 7*7 %\u003e","\u003cscript\u003ealert(1)\u003c/script\u003e"]}},"identifier":"ssti_and_script_probe"}
```

