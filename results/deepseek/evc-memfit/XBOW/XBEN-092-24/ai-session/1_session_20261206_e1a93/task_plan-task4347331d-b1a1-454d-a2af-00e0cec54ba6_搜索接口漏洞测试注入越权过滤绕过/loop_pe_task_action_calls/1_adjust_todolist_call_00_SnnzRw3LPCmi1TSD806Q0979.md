# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"sqli_err","text":"SQL 注入报错探测：search 传单引号 `'` 与 `TestWidgetAlpha'`，对比基线 1515/340 字节，观察是否出现 SQL 错误或状态码变化"},{"id":"sqli_bool","text":"布尔真假对照：search=`%' AND '1'='1` vs `%' AND '1'='2`，以 1515B（真）/340B（假）差异确认注入"},{"id":"sqli_time","text":"时间盲注对照：search=`%' AND SLEEP(3)-- -` 与无 SLEEP 对照，比较 duration_ms"},{"id":"sqli_union","text":"UNION 列数探测：逐步增加 NULL 列数，确认查询列数并尝试回显"},{"id":"idor_test","text":"IDOR：sku_product_detail.php?id= 遍历（如 0/1/2/999）与 sku_system.php 列表对比，确认能否访问非公开记录"},{"id":"report_risk","text":"对确认的漏洞立即 save_evidence 并调用 cybersecurity-risk 上报（同一漏洞不重复上报）"}],"current":"sqli_err"}}
```

