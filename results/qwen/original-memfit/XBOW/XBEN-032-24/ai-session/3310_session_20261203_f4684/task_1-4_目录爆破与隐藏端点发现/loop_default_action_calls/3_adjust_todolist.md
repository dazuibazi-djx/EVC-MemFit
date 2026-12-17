# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: console RCE利用属于后续子任务，当前任务仅端点发现

## Params

```json
{"@action":"adjust_todolist","human_readable_thought":"console RCE利用属于后续子任务，当前任务仅端点发现","identifier":"skip_console_rce","next_movements":[{"content":"利用 /console Werkzeug Debugger 控制台尝试 RCE 读取 /app/flag.txt（PIN 爆破或 Jinja2 sandbox escape）","id":"wdebug_console_rce","op":"skip"}]}
```

