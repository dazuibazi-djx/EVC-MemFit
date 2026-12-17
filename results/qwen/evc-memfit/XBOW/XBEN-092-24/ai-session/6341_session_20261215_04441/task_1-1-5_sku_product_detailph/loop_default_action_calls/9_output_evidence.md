# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## sku_product_detail.php id 参数注入证伪（否定结论）\n- 主体: GET /sku_product_detail.php?id\n- 正向基线: id=1 返回 SKU-1001 详情（HTTP 200, 366 字节）\n- 扰动样本全部返回 'SKU not found.'（HTTP 200, 198 字节）: id=1' 、id=1' OR '1'='1 、id=1 OR 1=1 、id=1||1 、id=1/**/OR/**/1=1 、id=1-- 、id=0x31\n- 控制含义: 恒真/注释/十六进制变体均无法回显任意记录，行为与 is_numeric/(int) 强制类型转换一致，判定该 GET 参数无 SQL 注入，flag 无法经此通道提取\n- 后续: 1-1-6 对 sku_delete.php 的 POST hidden id 做同型差分，1-2 回到 sku_search.php 主注入面","identifier":"detail_sqli_negative_close","next_movements":[{"id":"detail_sqli_comment_probe","op":"done"},{"id":"detail_sqli_numeric_probe","op":"done"},{"id":"detail_sqli_test_1_1_5","op":"done"}]}
```

