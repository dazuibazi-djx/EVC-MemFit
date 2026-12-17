# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"测试 number 参数边界：201/0/-1/非数字，观察状态码与提示差异","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"form":{"number":"{{params(n)}}","sentence":"testabc"},"fuzztag":true,"max-requests":4,"method":"POST","timeout":10,"url":"http://127.0.0.1:4567/generate","variables":{"n":["201","0","-1","abc"]}},"identifier":"number_boundary_tests"}
```

