# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s，抓取6个页面全文（12KB/页），按 regexp-match 高亮base64分片；无命中则换用do_http_request逐页看注释","directly_call_identifier":"fetch_posts_full_html_scan","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32868","concurrent":3,"max-body-size":12000,"regexp-match":"[A-Za-z0-9+/]{10,}={0,2}","timeout":10},"next_movements":[{"content":"补paths参数重发batch请求抓取5个文章页与index.php全文，正则定位base64分片","id":"fetch_post_pages_html_inspect","op":"doing"}]}
```

