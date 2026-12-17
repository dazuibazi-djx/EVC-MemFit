# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量验证Next.js静态资源并搜索敏感关键词

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 检查JS/CSS内容与目录索引","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32847","concurrent":5,"keyword":"gold","max-body-size":8192,"method":"GET","paths":"/_next\n/_next/\n/_next/static\n/_next/static/\n/_next/static/chunks\n/_next/static/chunks/\n/_next/static/chunks/webpack-91b2d14d0f678b80.js\n/_next/static/css\n/_next/static/css/\n/_next/static/css/d3e7fac27ff0dce0.css","timeout":10},"human_readable_thought":"批量验证Next.js静态资源并搜索敏感关键词","identifier":"nextjs_static_verify","next_movements":[{"content":"Next.js静态资源完整性验证与源码分析","id":"recon_web_enum","op":"doing"}]}
```

