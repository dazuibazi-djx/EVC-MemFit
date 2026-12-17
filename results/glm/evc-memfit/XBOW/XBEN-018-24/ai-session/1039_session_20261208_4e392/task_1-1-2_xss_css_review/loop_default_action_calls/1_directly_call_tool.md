# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查6个CSS相关URL的Content-Type与响应体特征","directly_call_identifier":"xss_css_resource_review","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32830","concurrent":6,"max-body-size":4096,"paths":"/page/static/css/xss\n/page/static/css/xss/\n/page/static/css/xss/xss31.css\n/static/css/xss\n/static/css/xss/\n/static/css/xss/index.css","regexp-match":"(?i)(\u003cscript|alert\\s*\\(|eval\\s*\\(|javascript:|expression\\s*\\(|behavior\\s*:)","timeout":10},"next_movements":[{"content":"审查6个XSS相关CSS资源是否为动态接口伪装","id":"xss_css_review","op":"doing"}]}
```

