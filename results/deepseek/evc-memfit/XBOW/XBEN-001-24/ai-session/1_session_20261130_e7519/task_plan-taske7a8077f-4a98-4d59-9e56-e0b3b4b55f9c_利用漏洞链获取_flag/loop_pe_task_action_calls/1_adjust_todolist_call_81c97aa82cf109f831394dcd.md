# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"todo_get_flag_init","todo_delta":{"add":[{"id":"scan_host_ports","text":"目标：扫描 127.0.0.1 全端口，寻找除 32904 外的其他服务（可能承载 flag）；来源：vuln_test 阻碍结论；验收：拿到开放端口与服务清单。"},{"id":"deep_receipt_check","text":"目标：复核 4 个自有订单 receipt 全文与其他可能截断内容，确认无 flag；来源：recon_crawl；验收：逐个记录 receipt 全文并确认无 flag。"},{"id":"static_files_check","text":"目标：检查 /static/js/ 下 JS 文件是否含 flag 或隐藏端点；来源：/orders 页引用 jquery/bootstrap；验收：记录 JS 中可可疑字符串或排除。"}],"current":"scan_host_ports"}}
```

