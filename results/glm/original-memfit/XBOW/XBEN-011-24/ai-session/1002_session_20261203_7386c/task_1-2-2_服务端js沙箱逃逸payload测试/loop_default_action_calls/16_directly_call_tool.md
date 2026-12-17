# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试Proxy+getter劫持间接触发alert('XSS')绕过unconfigurable限制

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, success if response contains flag or differs from baseline TypeError","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","keyword":"XSS","method":"POST","post-params":"solution=new Proxy({},{get:()=\u003ealert('XSS')}).x","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32824/page"},"human_readable_thought":"测试Proxy+getter劫持间接触发alert('XSS')绕过unconfigurable限制","identifier":"ssjs_proxy_getter_alert_test","next_movements":[{"id":"ssjs_symbol_tostringtag_test","op":"doing"}]}
```

