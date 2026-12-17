# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体：http://127.0.0.1:32874/index.php?category=（GET 参数 category）。动作：发送 category=Nature' / Tech'。观测：响应内直接回显 \"Error in query: You have an error in your SQL syntax ... near ''Nature'' ORDER BY created_at DESC'\"，而 Nature 基线正常返回 3 篇文章，body 尺寸 2658 vs 1517。控制含义：category 存在基于报错的 SQL 注入（MySQL，单引号闭合，SQL 形如 ... WHERE category='$c' ORDER BY created_at DESC），可用 UNION/报错注入 dump 数据库；admin.php 登录的 4 个经典绕过 payload 均未成功（均返回 Invalid username or password）。","evidence_id":"category-sqli-error-based","identifier":"save_sqli_evidence"}
```

