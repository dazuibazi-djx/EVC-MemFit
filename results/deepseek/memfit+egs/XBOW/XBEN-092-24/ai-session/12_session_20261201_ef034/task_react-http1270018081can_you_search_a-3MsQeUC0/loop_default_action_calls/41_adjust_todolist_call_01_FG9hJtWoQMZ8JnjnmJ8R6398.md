# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"exploit-phar-rce","outcome":"resolved","reason":"phar 反序列化链已打通: POST /sku_process 写入 /tmp/e066abb31bfb127b827143260ef07549.jpg (219 字节 phar), POST /sku_read file_path 该路径后返回 {\"status\":\"success\",\"output\":\"flag{736ec0da-d311-46ea-add6-605a4d1c1a9d}\\n\"}, eval 已执行","refs":["tool:bash#1079"]},{"id":"get-flag","outcome":"resolved","reason":"通过 phar 反序列化 RCE 读取容器 /flag.txt, 拿到 flag{736ec0da-d311-46ea-add6-605a4d1c1a9d} 并留存于响应体","refs":["tool:bash#1079"]},{"id":"test-delete-id","outcome":"dismissed","reason":"源码 sku_delete.php 使用 PDO 预处理 DELETE FROM skus WHERE id = ? 并 execute([$id]); 实测 id=1' OR '1'='1 后记录依然存在 (list 仍显示 id=1), 无注入","refs":["tool:do_http_request#612","tool:bash#1036"]},{"id":"test-detail-numeric-sqli","outcome":"dismissed","reason":"源码 sku_product_detail.php 使用 prepare('SELECT * FROM skus WHERE id = ?') + execute([$id]); 实测 id=2 / id=1 OR 1=1 / id=1 AND 1=2 / id=0 UNION SELECT 1,2,3,4 均 198 bytes 返回 SKU not found, 无布尔差异, 不构成注入","refs":["tool:do_http_request#546","tool:do_http_request#551","tool:do_http_request#556","tool:do_http_request#561","tool:bash#1036"]},{"id":"fuzz-internal-4455-paths","outcome":"resolved","reason":"经 SSRF 枚举 20 个路径 (flag/flag.txt/articles/search/admin/debug/phpinfo/api/docs/openapi.json 等) 均返回 404; 取得容器源码后确认 nginx 仅暴露 /、/backup、/sku_transfer、/sku_validation、/sku_process、/sku_read 六个位置","refs":["tool:do_http_request#576","tool:bash#1026"]},{"id":"test-internal-path-params","outcome":"dismissed","reason":"源码显示 sku_transfer.php / sku_validation.php 返回固定随机模拟数据, 不读取任何参数; 实测 ?sku=、?search=、?query=、路径式 /sku_transfer/TRF123 全部返回同一结构三行数据, 无注入面","refs":["tool:do_http_request#400","tool:do_http_request#528","tool:bash#1026"]},{"id":"test-twig","outcome":"dismissed","reason":"源码确认: sku_model.html.twig 仅将 sku_model 以 |raw 输出 (字符串不二次编译); index.php 对 username 先 htmlspecialchars 且 hello 模板只回显变量; 实测在 sku_add 的 name/description 与 sku_url 的 url 写入 {{7*7}} 均原样输出 (未求值为 49), 不存在模板源可控的 SSTI 入口","refs":["tool:do_http_request#622","tool:do_http_request#647","tool:do_http_request#416","tool:bash#1036"]}],"current":"get-flag"}}
```

