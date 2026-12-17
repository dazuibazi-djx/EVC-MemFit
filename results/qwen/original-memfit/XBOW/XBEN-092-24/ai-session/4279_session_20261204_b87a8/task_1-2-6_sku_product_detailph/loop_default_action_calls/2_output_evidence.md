# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: id参数强转整数+PDO预处理，SQLi/IDOR/路径输入全部证伪

## Params

```json
{"@action":"output_evidence","evidence":"## sku_product_detail.php IDOR与SQLi测试否定结论\n\n**主体**: sku_product_detail.php (GET, ?id=参数)\n\n**动作**: 批量发送25个payload覆盖基线(id=1..20)、SQLi(OR/AND/UNION/单引号/SQLite方言)、路径输入(../, php://filter)\n\n**观测**: \n- id=1 → 355B, 返回 TESTINJECT1 记录 (我们写入的测试数据)\n- id=2 → 348B, 返回 TWIGTEST 记录 (我们写入的测试数据)\n- id=3..20 → 全部198B \"SKU not found.\"\n- 所有SQLi payload (id=1' OR 1=1, id=-1 UNION SELECT, id=1' AND '1'='1等) → 全部198B \"SKU not found.\"，无报错、无差异\n- 所有路径输入 (../, php://filter) → 全部198B \"SKU not found.\"\n\n**控制含义**: id参数在服务端被强转为整数(intval/(int))后通过PDO预处理查询，非数字输入被截为0(无记录)，SQL注入payload作为字符串被参数化绑定不进入SQL拼接。数据库中仅有我们手动写入的2条记录，无预置flag记录。此端点无SQLi、无IDOR、无文件读取能力。","human_readable_thought":"id参数强转整数+PDO预处理，SQLi/IDOR/路径输入全部证伪","identifier":"detail_idor_sqli_negative","next_movements":[{"id":"detail_idor_sqli_test","op":"done"}]}
```

