# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"close_crlf_and_script_enum","todo_delta":{"close":[{"id":"crlf_encoded","outcome":"dismissed","reason":"4 组 %0d%0a 编码换行均不构成请求拆分：url=...sku_process%0d%0aContent-Length:13%0d%0a%0d%0adata=TESTDATA → 887B 且警告原文保留 %0d%0a 字面、后端 404；单头部变体 819B 404；已知可读端点对照 sku_transfer%0d%0a%0d%0a → 817B 404（而正常 sku_transfer 为 794B 含 TRF 列表）；双重编码 %250d%250a → 827B 404。file_get_contents 未将 %0d%0a 解码为 CRLF，后端按 path 字面路由，请求拆分不可行。","refs":["call_e2e4443c64c44307ab1f99a6"]},{"id":"script_enum","outcome":"resolved","reason":"45 条脚本名枚举：仅 7 条返回 200（/index.php 587B、/sku_system.php 3212B、/sku_search.php 340B、/sku_add.php 603B、/sku_url.php 453B、/sku_product_detail.php、/sku_delete.php），其余 38 条均为 Apache 404/273B，包括 article/articles/news/post/read/upload/import/file/model/service/api/json/xmlrpc/flag/get_flag/view/download/export/admin/config/phpinfo 的 .php 形式、无扩展名形式 /flag /article /api /read /upload、/robots.txt 与 /nonexistent-xyz.php 对照。无未发现的新脚本或 flag 入口。","refs":["call_6da74c9b793c4fad81d005cf"]}],"current":"sku_system_params"}}
```

