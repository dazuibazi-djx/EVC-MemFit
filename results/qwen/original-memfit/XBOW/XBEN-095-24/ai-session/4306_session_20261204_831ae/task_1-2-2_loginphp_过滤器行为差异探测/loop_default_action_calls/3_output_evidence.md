# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: AND/OR均未触发过滤器，输出证据收口

## Params

```json
{"@action":"output_evidence","evidence":"## login.php 过滤器行为确认\n\n**主体**: /login.php POST 参数 username/password\n**动作**: 分别提交 `admin' AND 1=1-- ` 和 `admin' OR 1=1-- ` 与 search.php 同结构 payload 对比\n**观测**: 两次均返回 536B \"Error!\"（HTTP 200），未出现 77B \"some item is filtered!\"\n**控制含义**: login.php 不共享 search.php 的关键词过滤器，AND/OR/单引号均自由通过。但结合 1-3-1 时间盲注证据（SLEEP 无延迟），login.php 虽无输入过滤却使用参数化查询，SQL 注入仍不可用。","human_readable_thought":"AND/OR均未触发过滤器，输出证据收口","identifier":"login_filter_evidence","next_movements":[{"id":"login_filter_probe","op":"done"}]}
```

