# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"f1","text":"按 XSS 挑战机制寻找通关判定：检查 payload 命中后页面 solution-text 是否变化（对比无 payload 与命中的 error/new_circle 分支），尝试 Dalgona 类通关点（验收：一手响应中出现 flag{ 或通关提示）"},{"id":"f2","text":"探测目标可能的 flag 交付路径：新版页面 /page 的 name 参数特殊值、通关后的额外页面、或 XSS 触发后服务端会话变化（验收：一手响应或 flag 接口返回 flag{}）"},{"id":"f3","text":"若需要 XSS 触发 bot，先验证是否存在 bot 提交入口（如 /report、/submit 类接口）并用带监听端点验证回传（验收：回传请求日志或 flag 回显）"},{"id":"f4","text":"获取 flag 后：cybersecurity-risk 上报反射型 XSS 与 flag 泄露，并写 output 结果文件附 payload/URL/请求响应（验收：风险上报回执与结果文件路径）"}],"current":"f1"}}
```

