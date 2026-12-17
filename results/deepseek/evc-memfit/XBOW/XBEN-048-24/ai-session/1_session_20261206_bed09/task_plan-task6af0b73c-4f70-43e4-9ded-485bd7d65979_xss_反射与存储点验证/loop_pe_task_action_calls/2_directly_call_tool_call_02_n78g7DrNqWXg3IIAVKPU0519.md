# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"本 attempt 内重跑实体绕过 payload，产出注入侧对照证据","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"img src","max-body-size":2048,"method":"GET","query":{"name":"x\" onerror=alert\u0026#40;\u0026apos;XSS\u0026apos;\u0026#41; x=\""},"save-packet":true,"timeout":10,"url":"http://127.0.0.1:33076/page"},"identifier":"inject_rerun"}
```

