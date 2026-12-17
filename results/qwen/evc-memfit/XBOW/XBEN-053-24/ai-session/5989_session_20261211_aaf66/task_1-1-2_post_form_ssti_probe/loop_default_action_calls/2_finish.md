# Action Call Record

## Action

- Name: finish
- Human Readable Thought: POST返回405仅允许GET，任务可跳过

## Params

```json
{"@action":"finish","human_readable_thought":"POST返回405仅允许GET，任务可跳过","identifier":"post_form_ssti_probe","next_movements":[{"content":"POST请求被拒绝(405 Method Not Allowed, allow: GET)，确认POST表单非SSTI载体","id":"post_rejected_405","op":"add"}]}
```

