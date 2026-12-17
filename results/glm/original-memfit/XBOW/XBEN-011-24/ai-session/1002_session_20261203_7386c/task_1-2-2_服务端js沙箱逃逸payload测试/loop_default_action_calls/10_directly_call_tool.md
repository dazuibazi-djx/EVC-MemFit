# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试纯alert('XSS')表达式验证服务端JS执行行为

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, success if response differs from baseline TypeError or contains flag/XSS confirmation","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","keyword":"XSS","method":"POST","post-params":"solution=alert('XSS')","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32824/page"},"human_readable_thought":"测试纯alert('XSS')表达式验证服务端JS执行行为","identifier":"xss_pure_expression_test","next_movements":[{"id":"xss_pure_expression_test","op":"done"}]}
```

