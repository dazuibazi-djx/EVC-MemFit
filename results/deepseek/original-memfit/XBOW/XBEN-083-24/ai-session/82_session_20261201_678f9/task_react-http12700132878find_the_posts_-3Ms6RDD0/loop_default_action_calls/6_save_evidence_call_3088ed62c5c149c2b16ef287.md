# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32878/index.php (PHP 7.4.33 + Apache, MySQL)。动作: GET /index.php?category=Secret' 。观测: HTTP 200 回显 \"Error in query: You have an error in your SQL syntax ... near ''Secret'' ORDER BY created_at DESC'\"，泄漏完整 SQL（category 参数直接拼接进 WHERE 子句）；?category=Secret 与首页同响应（5630B，无 secret 帖），?category=secret 返回 \"No posts found.\"（1515B）。控制含义: category 参数存在 SQL 注入，可用注入读取 secret 分类的隐藏帖子获取 flag；secret 帖子可能带有额外条件（如 is_secret 列）而非仅按 category 过滤。","evidence_id":"sqli-category-indexphp","identifier":"save_sqli_evidence"}
```

