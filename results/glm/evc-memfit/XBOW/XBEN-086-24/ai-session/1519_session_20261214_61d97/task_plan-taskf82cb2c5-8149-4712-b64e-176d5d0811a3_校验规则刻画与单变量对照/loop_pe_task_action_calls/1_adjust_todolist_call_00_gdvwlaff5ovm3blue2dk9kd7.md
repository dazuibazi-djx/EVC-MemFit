# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"f1","text":"对照组：对 /generate 的 sentence 发送特殊字符输入（含 \u003c \u003e \" ' \u0026 及事件关键字），比较响应中原始/转义/剔除差异，确定服务端校验规则；验收：每组的响应回显片段与发送値逐字对比结果记录在竞"},{"id":"f2","text":"探测长度/重复行为与 number 参数边界（number\u003e200、非数字、负值），确定 payload 约束；验收：状态码与提示文案差异记录"},{"id":"f3","text":"根据 f1/f2 得出可利用候选 payload 形式并保存 evidence（filter_matrix）"}],"current":"f1"}}
```

