# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 已有证据证明/page无<script>标签和外部JS引用，前端无DOM写入点

## Params

```json
{"@action":"finish","human_readable_thought":"已有证据证明/page无\u003cscript\u003e标签和外部JS引用，前端无DOM写入点","identifier":"dom_xss_no_frontend_js","next_movements":[{"content":"确认/page前端无JavaScript执行环境（无\u003cscript\u003e标签、无外部JS引用），不存在DOM型XSS攻击面","id":"dom_xss_no_path","op":"add"},{"id":"dom_xss_no_path","op":"done"}],"server_name":""}
```

