# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:8080/search.php POST username 参数。动作: 批量发送注入探针。观测: WAF 黑名单触发词导致响应为 \"some item is filtered!\"：`--`, `and`, `or`(与#组合时), `union select`; 通过的词: `'`, `or`(单独), `OR`, `select`, `union`, `admin'#`, `information`, `sleep`, `case`。正常输入 admin 返回 \"User exists: admin\"，说明注入点可回显查询结果。控制含义: 可用 `#` 注释 + 回显型 UNION 注入提取数据，需避免被过滤的 `--`/`and`/`or`...组合。","evidence_id":"phpabusers-search-sqli-waf","identifier":"save_sqli_evidence"}
```

