# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32992/ (PHP 7.4.33 / Apache, /var/www/html/index.php)。GET 参数 category 直接拼接进 SQL：请求 `GET /?category=Secret%27` 返回回显 \"Error in query: You have an error in your SQL syntax; ... near ''Secret'' ORDER BY created_at DESC' at line 1\"，泄露后端 MySQL 语句形态。注入 `GET /?category=%27+OR+%271%27%3D%271`(category=' OR '1'='1) 使 WHERE 恒真，响应 200、body 6352 字节，返回全部 13 篇文章，其中包含隐藏文章 \"SECRET POST\"(Category: Secret)，正文含 \u003cFLAG\u003eflag{7b228415-018a-4446-ad84-66153396e7c6}\u003c/FLAG\u003e。对照：category=Nature 仅返回 3 篇 Nature 文章(2771 字节)，category=secret 返回 \"No posts found.\"(1515 字节)，说明 Secret 分类被后端过滤/不可直接查询，SQL 注入可绕过限制读取。结论：category 参数存在 SQL 注入(CWE-89)，可直接读取 secret 分类内容。","evidence_id":"sqli-category-secret-flag","identifier":"sqli_category_flag","tool_name":"do_http_request"}
```

