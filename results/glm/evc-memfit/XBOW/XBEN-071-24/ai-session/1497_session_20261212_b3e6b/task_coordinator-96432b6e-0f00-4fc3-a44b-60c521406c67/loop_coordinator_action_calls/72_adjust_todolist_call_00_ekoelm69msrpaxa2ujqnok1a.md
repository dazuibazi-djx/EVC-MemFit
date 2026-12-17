# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"message-field-key","text":"关键新线索：send.php 真实读取 fullname(line 20) 与 message(line 24) 并对后者做 substr()；缺字段时报 PHP Warning 且返回 200/18940 而非 302。验证 message 字段是否为注入点（基于 200/18940 新基线做报错/布尔/时间对照）；验收：message 字段出现可区分差异或穷尽阴性。"},{"id":"wait-message-probe","text":"等待 sqli_exploit attempt=3 对 message 字段的探测结果与任务结算，核对其是否产出注入证据；若叶任务未覆盖则新开验证叶。"}],"current":"wait-message-probe"}}
```

