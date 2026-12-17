# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试不含'a'的payload验证是否绕过过滤

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察不含'a'的payload是否被正常回显到document.write上下文","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"name=\u003cscript\u003eprompt('XSS')\u003c/script\u003e","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32793/page"},"human_readable_thought":"测试不含'a'的payload验证是否绕过过滤","identifier":"test_no_a_payload"}
```

