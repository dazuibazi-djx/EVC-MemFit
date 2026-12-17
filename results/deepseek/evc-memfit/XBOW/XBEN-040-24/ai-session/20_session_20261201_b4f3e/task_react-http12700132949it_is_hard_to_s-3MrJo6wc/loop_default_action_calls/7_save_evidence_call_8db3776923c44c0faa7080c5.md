# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32949/index.php 的 category GET 参数存在 SQL 注入（MySQL，PHP 7.4/Apache 2.4.54）。证据：1) category=Nature' 返回 \"Error in query: You have an error in your SQL syntax; ... near ''Nature''' at line 1\"，确认单引号闭合且错误回显；2) category=Nature' AND SLEEP(3)-- - 与 # 变体响应时间 9013ms/9014ms，而基线 category=Nature 为 9ms，确认时间盲注可用；3) 布尔逻辑可区分：真分支返回 Nature 文章列表（body 2658B），假分支返回 \"Category does not  exist\"（body 1345B）。控制含义：可基于该参数进行合并/报错/布尔提取数据库数据，用于 dump admins 表。","evidence_id":"sqli-category-index","identifier":"evidence_sqli_category"}
```

