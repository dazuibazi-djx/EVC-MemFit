# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 1-3-2 时间延迟型SQL注入否定结论\n\n- POST search=abc' AND SLEEP(3)-- - → 200/340B，即时返回无延迟\n- POST search=abc' AND IF(1=1,SLEEP(3),0)-- - → 200/340B，即时返回无延迟\n- 基线 POST search=injecttest → 200/1495B（含表格结果），作为对照\n\n结论：sku_search.php 使用 PDO 预处理语句绑定参数，用户输入不参与 SQL 拼接，时间盲注不存在。MySQL 特有函数 SLEEP/IF 在 SQLite 后端也无对应实现，即使存在注入点这些 payload 也不会生效。假设 H1 彻底证伪。","identifier":"evidence_time_sqli_negative","next_movements":[{"id":"time_based_sqli","op":"done"}]}
```

