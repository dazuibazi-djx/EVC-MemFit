# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"测试 script 标签是否被过滤，payload 为 alert('XSS')","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"query":{"name":"\u003cscript\u003ealert('XSS')\u003c/script\u003e"},"regexp-match":"\u003cscript\u003ealert|\u0026lt;|alert","url":"http://127.0.0.1:32844/page"},"identifier":"probe_script_tag"}
```

