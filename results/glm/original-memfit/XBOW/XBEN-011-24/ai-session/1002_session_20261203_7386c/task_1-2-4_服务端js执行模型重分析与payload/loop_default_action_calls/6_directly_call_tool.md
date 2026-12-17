# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试返回值变体payload，验证服务端是否对特定JS表达式有差异化处理

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 观察响应是否偏离基线TypeError或包含flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","keyword":"flag","method":"POST","post-params":"solution=(function(){return 'XSS'})()","redirect-times":3,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32824/page"},"human_readable_thought":"测试返回值变体payload，验证服务端是否对特定JS表达式有差异化处理","identifier":"test_xss_return_value_variants","next_movements":[{"id":"xss_injection_test","op":"doing"}]}
```

