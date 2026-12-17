# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"backslash_probe","text":"反斜杠边界探测：search=\\ 与 search=%\\ 在 addslashes/仅删引号 两种实现下应产生不同结果（后者会因转义闭合引号而报 SQL 错），据此判定转义机制并评估能否绕过"},{"id":"ssti_probe","text":"待探索：sku_url.php 拉取内容是否进入 Twig 渲染（提交 {{7*7}} 与 URL 内容对比），判定 SSTI 可行性"}],"close":[{"id":"ssrf_parse","outcome":"resolved","reason":"url 解析语义已确认：http://example.com/ → \"Invalid port. Only connections to port 4455 are allowed.\"（609B）；file:///var/www/html/sku_url.php → 同样 Invalid port；/sku_transfer（纯路径）→ \"Invalid URL\"（558B）；http://127.0.0.1:4455/sku_transfer/../sku_validation → 200 且返回 validation 数据（路径原样拼接，路径穿越有效）；错误回显显示实际请求为 http://skumodel:4455\u003cpath\u003e，说明 host 被固定为内部主机 skumodel、端口必须 4455、仅 path 可控。","refs":["call_01_pKT2oGtWj5RiqFN9GT3c3193"]},{"id":"internal_enum","outcome":"resolved","reason":"12 包路径枚举（/sku_all /sku_list /sku_article /article /articles /flag /sku_flag /admin /status /health /sku /sku_info）全部 404，仅 /sku_transfer、/sku_validation、/sku_process 三个接口存在（已在一手响应中确认），无文章/flag 相关路由。","refs":["call_00_mamTK3xscxQsuziVGe7S2754"]},{"id":"ssrf_scope","outcome":"resolved","reason":"范围已定界：非 4455 端口（example.com:80、file://）均被拒绝并回显 \"Invalid port. Only connections to port 4455 are allowed.\"；host 由服务端固定为 skumodel；故 SSRF 仅能在 4455 端口内枚举 path，不存在任意主机/端口打内网能力。"}],"current":"backslash_probe"}}
```

