# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 4种绕过变体全部被拦截，输出否定证据并收口

## Params

```json
{"@action":"output_evidence","evidence":"## UNION 注入路径否定结论\n\n对 /search.php POST 参数 `username` 执行 4 组绕过 payload，全部被关键词过滤器拦截（响应 77B \"some item is filtered!\"）：\n\n| # | Payload 变体 | 结果 |\n|---|---|---|\n| 1 | `admin' UNION SELECT 1-- ` | FILTERED |\n| 2 | `admin' UnIoN SeLeCt 1-- ` (大小写混合) | FILTERED |\n| 3 | `admin' UNUNIONION SELSELECTECT 1-- ` (双写) | FILTERED |\n| 4 | `admin'%2555%254e%2549%254f%254e%2553%2545%254c%2545%2543%2554 1-- ` (双重编码) | FILTERED |\n\n**结论**：UNION 注入路径不可用。过滤器对 UNION/SELECT 做大小写不敏感的关键词匹配，双写和编码绕过均无效。search.php 的 SQL 注入攻击面（报错注入、UNION 注入）在现有绕过手段下均被阻断，需转向 login.php 认证绕过或其他攻击向量。","human_readable_thought":"4种绕过变体全部被拦截，输出否定证据并收口","identifier":"union_sqli_filtered_conclusion","next_movements":[{"id":"union_filter_bypass","op":"done"}]}
```

