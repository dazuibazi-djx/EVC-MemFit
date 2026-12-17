# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"current":"ssti","update":[{"id":"recon","text":"侦察完成：step3 页面将注册 name 注入 \u003cscript\u003ealert(\"Hello \u003cname\u003e. Just Now up to 50% OFF \")\u003c/script\u003e 动态 JS（DjangoTemplates 渲染），注入点为 step1 的 name 字段"},{"id":"ssti","text":"用 name={{7*7}} 重新注册并在 step3 验证 SSTI 求值（预期显示 49），随后用 Django SSTI payload 读取 flag（验收：响应拿到 flag 原文并沉淀证据）"}]}}
```

