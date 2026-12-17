# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 

## Params

```json
{"@action":"finish","evidence":"## sku_system.php SQL 注入测试结论\n\n**主体**: /sku_system.php POST id 参数\n**测试覆盖**: 单引号 / 布尔盲注 / 时间盲注 / UNION SELECT\n**观测结果**:\n- 单引号 Payload (id=1'): 响应 200 OK，返回完整 SKU 列表 (14474 字节)，无 SQL 错误回显\n- 布尔盲注 true/false (id=1' AND '1'='1 / id=1' AND '1'='2): 两次响应均为 14474 字节，无差异\n- 时间盲注 (id=1' AND SLEEP(5)--): 响应时间约 15ms，无延迟\n- UNION SELECT (id=1' UNION SELECT null,null,null,null,null--): 无额外行数据回显，无 SQL 错误\n**控制含义**: sku_system.php 的 id 参数不存在 SQL 注入漏洞。该攻击面已排除，应转向 SSRF（sku_url.php）、命令注入、文件包含等其他攻击面继续渗透测试。","identifier":"sku_system_sqli_conclusion","next_movements":[{"id":"test_sku_system_sqli_union","op":"done"},{"id":"test_sku_system_sqli_time_blind","op":"done"}]}
```

