# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: POST方式测试name参数XSS绕过

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查POST name参数是否绕过过滤并回显payload","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32846","concurrent":5,"content-type":"application/x-www-form-urlencoded","keyword":"XSS","max-body-size":8192,"method":"POST","redirect-times":3,"timeout":10},"human_readable_thought":"POST方式测试name参数XSS绕过","identifier":"post_page_name_xss_bypass","next_movements":[{"id":"test_post_name_xss","op":"doing"}]}
```

