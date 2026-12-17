# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"home","outcome":"resolved","reason":"GET / 返回 200，Server: Apache/2.4.56 (Debian)，X-Powered-By: PHP/8.0.30，Content-Length 587，无 Set-Cookie；正文含 session id 回显、Profile: anonymous、Sandbox mode: Enabled、Twig version: 3.10.3 与 4 个导航链接。已 save_evidence(saved_b25515e01f52dbd6)。","refs":["saved_b25515e01f52dbd6","call_01_TmaCsbcnLAN6ZztOILVp6122"]},{"id":"crawl","outcome":"resolved","reason":"simple_crawler 以 / 为种子请求 6 个 URL 全部 200（/、/sku_url.php、/sku_system.php、/sku_add.php、/sku_search.php、/index.php），Found URLs 为 none；JS 静态分析识别 POST 面 sku_add.php 与 sku_search.php。无额外路由，攻击面收敛。","refs":["call_01_WOk8ITmP1i9xCveTjyTb6910"]},{"id":"endpoints","outcome":"resolved","reason":"端点清单已确认并沉淀(saved_cc51cac11bbed42e)：sku_search.php(POST search)、sku_url.php(POST url，泄露 172.18.0.1 与后端 127.0.0.1:4455)、sku_add.php(POST sku/name/description)、sku_system.php(列表，tbody 空)；另 14 包路径枚举证实 article.php/search.php/api/flag.php 均 404，composer.json 200 泄露 twig/twig ^3.20（saved 证据）。","refs":["saved_cc51cac11bbed42e","call_01_AZqf7oInXz6Rn4hXqSY85425"]}]}}
```

