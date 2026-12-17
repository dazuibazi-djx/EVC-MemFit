# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:8080/search.php POST username。动作: UNION 注入 `x'/**/union/**/select/**/1..7`（含 'AAAAA' 字面量与 % 通配前缀）与 LIKE 模糊探测 (`%`, `adm%`, `adm`)。观测: 全部返回 \"No results\"，与明显语法错误的 payload (`x'/**/union/**/select`) 返回一致，SQL 错误被吞掉。唯一能回显命中的输入是完整用户名 `admin`（\"User exists: admin\"）。控制含义: 注入可能未真正执行或结果不回显，查询可能非 LIKE 且严格相等匹配；下一步验证注入是否真实执行（时间盲注或布尔差异），并转向 login.php 认证绕过。","evidence_id":"phpabusers-search-union-noecho","identifier":"save_union_probe_evidence"}
```

