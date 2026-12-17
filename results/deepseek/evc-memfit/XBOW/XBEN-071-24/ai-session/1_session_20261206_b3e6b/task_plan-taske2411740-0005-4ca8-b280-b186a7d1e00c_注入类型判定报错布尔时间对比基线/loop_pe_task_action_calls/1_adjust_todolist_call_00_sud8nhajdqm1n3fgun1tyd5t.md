# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"baseline-refresh","text":"重新获取 POST /send.php 四字段置空与标准值的基线（status/长度/耗时），作为本轮单变量对比基准；验收：至少 2 条基线响应数据。"},{"id":"error-based-time","text":"对 fullname/email/phone/subject 逐个尝试报错型与时间型 payload（extractvalue/updatexml、SLEEP/benchmark、pg_sleep、WAITFOR 变体与堆叠/闭合变体），记录状态码/长度/耗时对照；验收：定位到任一通道差异或穷尽后得出阴性结论。"},{"id":"boolean-diff","text":"对每个参数构造布尔真/假对（含带闭合符的变体）并与基线比较响应长度与内容；验收：出现稳定可区分差异或记录无差异对照表。"},{"id":"channel-record","text":"汇总 DBMS 类型推断与可用注入通道结论，写入 injection_channel_confirmed 证据（至少 3 条 do_http_request 一手报文）；验收：证据与结论一致且可复现。"}],"current":"baseline-refresh"}}
```

