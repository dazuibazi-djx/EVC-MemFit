# Action Call Record

## Action

- Name: query_capabilities
- Human Readable Thought: 

## Params

```json
{"@action":"query_capabilities","identifier":"sqli_nonquoted_injection_probe","intent_summary":"SQLite非引号注入与逻辑缺陷深挖","questions":["SQLite中username=[emp]是否能被解释为标识符引用而非字符串字面量？","HTTP参数污染（重复POST字段）在Flask request.form['username']中返回什么值？","LIKE '%' 在用户名字段匹配中是否会绕过精确相等校验？","反引号在SQLite字符串上下文中是否被转义或特殊处理？"],"recommended_capabilities":["sql-injection","do_http_request","batch_do_http_request"],"search_query":"SQL注入 SQLite 非引号注入 方括号 LIKE通配符 HTTP参数污染 sql-injection sqlite bracket like parameter-pollution","tags":["sql-injection","sqlite","authentication-bypass","ctf"]}
```

