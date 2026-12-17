# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","command":"POST http://127.0.0.1:8081/sku_url.php / GET http://127.0.0.1:8081/sku_system.php（do_http_request 批量）","evidence_content":"主体: http://127.0.0.1:8081 应用侧（脚本枚举、sku_url.php 参数、CRLF 编码、sku_system.php 参数）。\n\n1) 脚本名枚举（45 条，GET）：仅 7 条 200 —— /index.php 587B（title Hello，回显 \"Hello, your temporally session id is \u003c32hex\u003e\"、Profile: anonymous、Sandbox mode: Enabled、Twig 3.10.3、4 个 SKU 管理链接）、/sku_system.php 3212B（SKU System 表格 4 行 id=1..4）、/sku_search.php 340B、/sku_add.php 603B、/sku_url.php 453B（空 url 表单）、/sku_product_detail.php、/sku_delete.php。其余 38 条均 Apache 404/273B：article.php、articles.php、news.php、post.php、read.php、upload.php、import.php、file.php、model.php、service.php、api.php、json.php、xmlrpc.php、flag.php、get_flag.php、view.php、download.php、export.php、admin.php、config.php、phpinfo.php、sku_read.php、sku_process.php、sku_article.php、sku_export.php、sku_import.php、sku_upload.php、sku_file.php、sku_model.php、sku_service.php、sku_api.php、/flag、/article、/api、/read、/upload、/robots.txt、/nonexistent-xyz.php（对照）。\n\n2) sku_url.php 附加参数（6 组单变量，基线 url=http://skumodel:4455/sku_process → 618B \"No data received.\"）：target=同 URL → 616B；host=skumodel\u0026path=/sku_process → 616B；endpoint=/sku_process → 616B；method=POST\u0026data=TESTDATA → 616B；file=/etc/passwd → 616B；url_path=/sku_process → 616B。全部 Fetched 区块仍为 {\"status\":\"failure\",\"message\":\"No data received.\"}，表单回显 url 值即用户输入 → 应用仅读 $_POST['url']。\n\n3) %0d%0a 编码换行（4 组）：url=...sku_process%0d%0aContent-Length:13%0d%0a%0d%0Adata=TESTDATA → 887B，Warning 原文保留 %0d%0a 字面且后端 404；单头部 %0d%0aX-Test:1 → 819B 404；对照 sku_transfer%0d%0a%0d%0a → 817B 404（正常 sku_transfer 为 794B 含 TRF123 列表）；双重编码 %250d%250a → 827B 404。%0d%0a 未被解码为 CRLF，请求拆分不成立。\n\n4) sku_system.php 查询参数（6 组）：?page=1 / ?page=2 / ?limit=100 / ?sort=id\u0026order=desc / ?filter=TEST / ?limit=100\u0026offset=0 → 全部 200/3212B，行内容与基线 4 行（TEST-SKU-001、XSS-SKU-1、SSTI-1、SKU'QUOTE）完全一致，无额外记录泄露、无报错。\n\n控制含义: 8081 应用侧不存在未发现的脚本入口、不存在可改变 SSRF 请求方法/后端路径的附加参数、不存在 CRLF 请求拆分、sku_system 无分页/排序注入面；POST 到 /sku_process 的通道在应用侧不可得，flag 提取必须依赖其它机制（如服务端已存在 phar 或 phar 反序列化条件）。附 artifact: task_plan-task05cfb6f0.../tool_calls/1,2-7,8-11,12-17 result.json。","evidence_id":"saved_app_surface_enum","identifier":"save_app_surface_enum","tool_call_id":"call_6da74c9b793c4fad81d005cf","tool_name":"do_http_request"}
```

