# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 提交纯XSS字符串字面量测试服务端是否检查eval返回值等于XSS","directly_call_identifier":"try_xss_string_literal","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"solution='XSS'","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32794/page"},"next_movements":[{"id":"try_eval_string_return","op":"doing"}]}
```

