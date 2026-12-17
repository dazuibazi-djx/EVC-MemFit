# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"message-field-sqli","outcome":"resolved","reason":"message 字段 11 个变体（引号、布尔对、SLEEP(3)、子查询 SLEEP、堆叠、UNION、extractvalue/updatexml、list）在保留 fullname 时全部 302/18568/3-13ms，无差异；另已证实 message 在 line 24 仅经 substr() 截断处理，未进入可影响响应的 SQL 分支。","refs":["call_00_kgu4bjg1wn2mvfpy8r2drst6"]},{"id":"warning-echo-probe","outcome":"resolved","reason":"已验证 200 Warning 回显位：缺字段时仅反射 PHP Undefined array key 与 substr() Deprecated 文本，message 载荷（引号/报错函数/ORDER BY/SLEEP）叠加后仍无 SQL 错误文本。回显位可读但不携带 SQL 执行错误。","refs":["saved_230c48235f34a7bb","saved_73e1586c6078c947"]}],"current":"union-order-by"}}
```

