# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量请求4个XSS相关CSS URL并检查内容与MIME类型

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to do_http_request if batch fails","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32826","concurrent":4,"keyword":"flag","max-body-size":8192,"method":"GET","paths":"/page/static/css/xss/xss5.css\n/page/static/css/xss/\n/static/css/xss/index.css\n/static/css/xss/","timeout":10},"human_readable_thought":"批量请求4个XSS相关CSS URL并检查内容与MIME类型","identifier":"batch_css_xss_review","next_movements":[{"content":"审查4个XSS相关CSS文件内容与MIME类型","id":"css_xss_content_review","op":"add"}]}
```

