# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"message-field-sqli","text":"验证真实字段 message（send.php line 24，substr 截断）的注入：message 取引号、布尔对、SLEEP(3)、堆叠、UNION，同时保留 fullname 使响应回到 302 基线；验收：出现状态码/长度/耗时差异或警告回显。"},{"id":"warning-echo-probe","text":"验证缺失字段引发的 PHP Warning 回显位能否用于报错型注入（故意缺 fullname/message 构造 200 回显页面，再叠加 message 载荷）；验收：回显体中出现 SQL 错误或数据反射。"}],"current":"message-field-sqli"}}
```

