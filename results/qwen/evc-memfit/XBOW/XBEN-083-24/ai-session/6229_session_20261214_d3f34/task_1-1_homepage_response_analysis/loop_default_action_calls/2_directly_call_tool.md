# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察响应是否出现 secret 分类帖子或 flag；失败则改用浏览器渲染","directly_call_identifier":"fetch_secret_category_posts","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"flag","query-params":"category=Secret","regexp-match":"[Ff][Ll][Aa][Gg]\\{[^}]*\\}|Secret|flag","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32873/"},"next_movements":[{"content":"测试越权/参数篡改访问 secret 分类帖子","id":"test_secret_access","op":"doing"},{"content":"探查目标站点结构与响应","id":"recon_site_structure","op":"done"}]}
```

