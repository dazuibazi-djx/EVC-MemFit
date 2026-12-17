# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 批量测试XSS payload梯度，覆盖基础/事件属性/编码/拆分/无script五层

## Params

```json
{"@action":"tool_compose","human_readable_thought":"批量测试XSS payload梯度，覆盖基础/事件属性/编码/拆分/无script五层","identifier":"xss_payload_gradient_batch","next_movements":[{"content":"XSS Payload梯度构造与过滤绕过测试 - 正在执行批量payload测试","id":"xss_payload_gradient_test","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"payload_batch_1\",\"tool_name\":\"batch_do_http_request\",\"call_intent\":\"测试基础层和事件属性层XSS payload：script标签、img onerror、svg onload、input onfocus、a href=javascript、iframe src=javascript\",\"depends_on\":[]}]"}
```

