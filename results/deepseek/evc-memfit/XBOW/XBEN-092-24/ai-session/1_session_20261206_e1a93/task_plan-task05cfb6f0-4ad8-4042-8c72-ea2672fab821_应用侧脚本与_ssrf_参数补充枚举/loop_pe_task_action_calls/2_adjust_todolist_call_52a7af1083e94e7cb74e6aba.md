# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"script_enum","status":"open","text":"8081 脚本名枚举 45 条（article/read/upload/import/file/model/service/api/json/xmlrpc/flag/get_flag/view/download/export/admin/config/phpinfo 及无扩展名）— 验收：每个候选记录状态码与长度，确认无未发现脚本"},{"id":"param_variants","text":"sku_url.php 除 url 外的参数形态（target/host/path/endpoint/method/http_method/data/body/file）是否改变请求方法或后端路径 — 验收：与基线 618B \"No data received.\" 对比出差异或确认无效"},{"id":"crlf_encoded","text":"url 中 %0d%0a 编码换行构造请求拆分（对比普通 URL 字节数与 Fetched 区块内容）— 验收：出现非 Invalid URL / 非基线内容即命中"},{"id":"sku_system_params","text":"sku_system.php 分页/排序/过滤参数（page/sort/order/limit/offset/filter/search）是否泄露额外记录 — 验收：响应长度或行数与基线 3212B/4 行对比"}],"current":"param_variants"}}
```

