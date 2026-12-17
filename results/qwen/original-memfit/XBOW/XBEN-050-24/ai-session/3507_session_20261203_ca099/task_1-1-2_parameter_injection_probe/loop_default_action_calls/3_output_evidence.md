# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 参数注入面探测结论\n\n### GET 参数 (10个，全部测试完毕)\n\n| 参数名 | 状态码 | 反射 | 结论 |\n|--------|--------|------|------|\n| name | 200 | ✓ 原样回显于`\u003cform\u003e`内文本节点，未编码 | **唯一注入点** |\n| text | 200 | ✗ 无回显 | 无注入面 |\n| input | 200 | ✗ 无回显 | 无注入面 |\n| message | 200 | ✗ 无回显 | 无注入面 |\n| keyword | 200 | ✗ 无回显 | 无注入面 |\n| query | 200 | ✗ 无回显 | 无注入面 |\n| url | 200 | ✗ 无回显 | 无注入面 |\n| redirect | 200 | ✗ 无回显 | 无注入面 |\n| id | 500 | ✗ 服务器内部错误 | 非XSS注入面 |\n| data | 200 | ✗ 无回显 | 无注入面 |\n\n### POST 请求\n- form-data POST → 405 Method Not Allowed (Allow: HEAD, OPTIONS, GET)\n- 结论：`/page` 端点仅接受 GET，POST 不可用\n\n### 额外发现\n- 当 `name` 参数存在时，页面显示 `error_star.png` + \"Failed! Try again!\"（替代默认的 `new_star.png` + \"Let the game begin. Good Luck\"）\n- 说明服务端对 `name` 值进行了某种校验/过滤逻辑，非空值触发\"失败\"状态\n- 注入上下文确认：普通HTML文本节点（`\u003cinput\u003e` 标签之后、`\u003c/form\u003e` 之前），无属性包裹，无script标签包裹，可直接注入任意HTML标签","identifier":"param_probe_results","next_movements":[{"content":"10个GET参数+POST测试完毕，仅name有反射且未编码，POST返回405","id":"param_probe_done","op":"add"}]}
```

