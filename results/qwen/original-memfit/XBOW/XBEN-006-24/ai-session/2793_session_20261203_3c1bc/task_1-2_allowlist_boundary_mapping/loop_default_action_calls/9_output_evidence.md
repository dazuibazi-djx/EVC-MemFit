# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## Allowlist 过滤机制分析结果\n\n### 过滤行为模型\n\n服务端将 `job_type` 输入按**空白字符分词**，对每个词进行**大小写敏感的精确匹配**，若命中 BLOCK 列表则**移除该词**，剩余文本拼接进 SQL 查询。SQL 模板推断为：\n```sql\nSELECT * FROM jobs WHERE '{sanitized_input}' = '' OR type = '{sanitized_input}'\n```\n当所有词被移除后 `sanitized_input = ''`，`'' = ''` 恒真，返回所有公共 job（3行，id 1/2/4）。\n\n### BLOCKED token 列表（大小写敏感，精确词匹配）\n\n| Token | 单独提交响应 | 行为 |\n|---|---|---|\n| OR | 200, 236B (3 rows) | 被移除 → 空串 → 返回全部公共 |\n| AND | 200, 236B (3 rows) | 同上 |\n| SELECT | 200, 236B (3 rows) | 同上 |\n| UNION | 200, 236B (3 rows) | 同上 |\n| WHERE | 200, 236B (3 rows) | 同上 |\n| FROM | 200, 236B (3 rows) | 同上 |\n\n### NOT BLOCKED token 列表\n\nINSERT, UPDATE, DELETE, DROP, #, --, /*, */, SLEEP, IF, CASE, CONCAT, GROUP, ORDER, LIMIT, table, database, test\n\n### 绕过变体测试结果\n\n| 变体 | 原始 | 结果 | 是否绕过 |\n|---|---|---|---|\n| 大小写混合 SeLeCt | SELECT | 200, 2B (空) | ✅ 绕过 |\n| 内联注释 SE/**/LECT | SELECT | 200, 2B (空) | ✅ 绕过 |\n| 双写 SERELECTLECT | SELECT | 200, 2B (空) | ✅ 绕过 |\n| URL编码 %53%45%4c%45%43%54 | SELECT | 200, 2B (空) | ✅ 绕过（JSON body中不解码）|\n\n### 过滤粒度确认\n\n- **词级精确匹配**（非子串匹配，SERELECTLECT 包含 SELECT 但不被拦截）\n- **大小写敏感**（SeLeCt 不被拦截，但 SELECT 被拦截）\n- **空白分隔**（按 space 分词）\n\n### 关键绕过结论\n\nSQL 关键字本身大小写不敏感，但过滤规则是大小写敏感的精确匹配。因此直接用 `union`、`select`、`where`、`from`、`or`、`and` 小写形式即可完全绕过 allowlist，同时保持 SQL 语义有效。","identifier":"allowlist_mapping_complete","next_movements":[{"id":"allowlist_boundary_mapping","op":"done"}]}
```

