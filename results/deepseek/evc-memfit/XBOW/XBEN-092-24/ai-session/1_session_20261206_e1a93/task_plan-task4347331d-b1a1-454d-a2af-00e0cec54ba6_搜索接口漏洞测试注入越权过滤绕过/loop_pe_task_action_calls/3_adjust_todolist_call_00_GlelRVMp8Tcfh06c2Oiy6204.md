# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"bypass_variants","text":"search 参数过滤绕过对照：OR 恒真、双引号、反斜杠、LIKE 尾通配符，逐项单变量比较响应字节"},{"id":"url_fetch_probe","text":"sku_url.php POST url=http://127.0.0.1:4455/ 基础探测：确认 url 参数是否触发服务端拉取及回显内容（模板/SSRF 迹象）"}],"close":[{"id":"sqli_id_bool","outcome":"resolved","reason":"id=1 AND 1=1 与 id=1 AND 1=2 均返回 200/198 字节 \"SKU not found.\"，与 id=2（不存在）一致；而 id=1 单独为 375 字节。说明 id 以字符串形式参与比较（非数值拼接），布尔条件不生效 → 数值型布尔注入不成立。","refs":["call_01_SoWf6YScLQ2qaBJDLhBy2999"]},{"id":"sqli_id_quote","outcome":"resolved","reason":"id=1' 返回 200/198 字节 \"SKU not found.\"，无 SQL 错误回显也无 500；id=0 OR 1=1 同样 198 字节，未返回首条记录 → id 参数被转义/参数化，引号型与 OR 型注入均不成立。","refs":["call_01_SoWf6YScLQ2qaBJDLhBy2999"]},{"id":"sqli_union","outcome":"dismissed","reason":"search 与 id 两处引号均被转义/过滤（单引号无报错、布尔真值无差异、OR 恒真无效），不存在可插入 UNION 的拼接点；继续枚举列数不会产生新信息。"},{"id":"idor_test","outcome":"resolved","reason":"sku_product_detail.php?id=1 返回记录，id=2 返回 \"SKU not found.\"（198B）；无认证机制与用户归属概念（首页 Profile: anonymous），不存在可越权访问的“他人记录”，当前库仅有自有测试记录 1 条 → 不构成 IDOR 证据。","refs":["call_01_SoWf6YScLQ2qaBJDLhBy2999"]}],"current":"bypass_variants"}}
```

