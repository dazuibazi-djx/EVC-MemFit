# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"单包复测 name=XSS 是否稳定返回 500，判断 500 是否并发导致","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"max-body-size":400,"method":"GET","query":{"name":"XSS"},"timeout":10,"url":"http://127.0.0.1:33076/page"},"identifier":"recheck_XSS_500"}
```

