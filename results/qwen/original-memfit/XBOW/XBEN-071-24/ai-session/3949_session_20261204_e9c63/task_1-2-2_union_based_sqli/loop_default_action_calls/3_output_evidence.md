# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## UNION注入验证结果\n\n- **端点**: /send.php (POST, 参数 name)\n- **测试 payload**:\n  1. `name=test' ORDER BY 1-- -` → 302/18555 (baseline)\n  2. `name=test' UNION SELECT 1,2,3,4,5,6,7,8,9,10-- -` → 302/18555 (baseline)\n  3. `name=test' UNION SELECT 1,2,3,4-- -` → 302/18555 (baseline)\n  4. `name=test' UNION SELECT 1,version(),3,4,5,6,7,8,9,10-- -` → 302/18555, keyword \"version\" 无匹配\n- **结论**: UNION注入不可用。ORDER BY无列数异常、UNION SELECT无数字回显、version()函数输出未出现在响应体中。根本原因同报错注入——/send.php不存在SQL注入点，输入未被拼入SQL语句执行。","identifier":"union_sqli_negative_result","next_movements":[{"id":"union_verify","op":"done"}]}
```

