# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"test-detail-numeric-sqli","text":"测试 sku_product_detail.php 的 id 参数数值型 SQL 注入 (id=2 基线, id=1 OR 1=1, id=1 AND 1=2, UNION SELECT 读数据); 验收: 布尔/联合查询造成行或内容差异的回显证据"},{"id":"fuzz-internal-4455-paths","text":"经 SSRF 枚举内部 4455 服务的其他路径 (flag/phpinfo/articles/article/search/admin 等) 寻找文章搜索接口; 验收: 发现未在首页文档列出的端点或 flag 响应"}],"close":[{"id":"test-index-ssti","outcome":"dismissed","reason":"GET /index.php?profile={{7*7}}、?name={{7*7}}、?profile=admin 三组响应均为 587 字节且 Profile 仍为 anonymous, 参数对渲染无任何影响, 页面仅固定输出 Twig 版本信息; index.php 参数不是模板注入入口","refs":["tool:do_http_request#513","tool:do_http_request#518","tool:do_http_request#523"]}],"current":"test-detail-numeric-sqli"}}
```

