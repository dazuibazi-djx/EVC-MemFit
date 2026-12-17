# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## Allowlist 过滤规则映射表 (任务 1-2-1 产出)\n\n| 测试变体 | Payload 示例 | 响应状态 | 判定 |\n|---|---|---|---|\n| 基线正常值 | `back-end` | 200 (81B) | ✅ 放行 |\n| 单引号触发 | `' OR '1'='1` | 500 (21B) | ❌ 拦截/异常 |\n| 双引号触发 | `\" OR \"1\"=\"1` | 200 (2B []) | ⚠️ 未触发SQL错误 |\n| UNION SELECT | `' UNION SELECT 1-- ` | 500 | ❌ 拦截 |\n| AND 逻辑符 | `' AND '1'='1` | 500 | ❌ 拦截 |\n| SLEEP函数 | `' AND SLEEP(5)-- ` | 500 (无延迟) | ❌ 拦截 |\n| 大小写混合 | `' uNiOn sElEcT 1-- ` | 500 | ❌ 拦截(不区分大小写) |\n| 内联注释 | `' UNI/**/ON SEL/**/ECT 1-- ` | 500 | ❌ 拦截 |\n| URL编码 | `%53%45%4C%45%43%54` | 500 | ❌ JSON层不解码或解码后仍拦截 |\n| 纯OR无关键字 | `' OR 1=1-- ` | 500 | ❌ 拦截 |\n\n### 过滤特征总结\n- **过滤器类型**: 全局关键字黑名单(非allowlist)，对SQL关键字进行子串匹配\n- **大小写敏感**: 否(uNiOn仍被拦截)\n- **注释绕过**: 无效(UNI/**/ON仍被拦截)\n- **编码绕过**: 无效(JSON body中URL编码不被解码或解码后仍匹配)\n- **可用替代语法**: 待验证。双引号payload返回200空集而非500，提示双引号可能不在字符串拼接上下文中或被不同处理；后续应测试不含被禁关键字的注入手法(如数字型注入、LIKE通配、算术运算)","identifier":"filter_rule_mapping_table","next_movements":[{"id":"output_filter_map","op":"done"},{"id":"bypass_allowlist","op":"done"}]}
```

