# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 已有可用payload(svg/onload)，多载体探测非必需，跳过收口

## Params

```json
{"@action":"finish","human_readable_thought":"已有可用payload(svg/onload)，多载体探测非必需，跳过收口","identifier":"skip_multi_carrier_probe","next_movements":[{"content":"前提不成立：name参数已确认可用payload(\u003csvg onload=alert('XSS')\u003e)，无需探测替代载体，直接推进浏览器验证","id":"multi_input_carrier_xss","op":"skip"}],"server_name":""}
```

