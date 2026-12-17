# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 7组payload全部发送完成，过滤机制已确认：黑名单关键字(script/onload/onmouseover/onerror)大小写不敏感

## Params

```json
{"@action":"finish","human_readable_thought":"7组payload全部发送完成，过滤机制已确认：黑名单关键字(script/onload/onmouseover/onerror)大小写不敏感","identifier":"finish_filter_probe","next_movements":[{"content":"构造绕过payload：测试onfocus/ontoggle/onstart等非黑名单事件处理器","id":"xss21_bypass_payloads","op":"add"}]}
```

