# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"surface-enum","text":"批量枚举常见路径/备份/配置端点并记录状态码与响应体大小, 以 5609 字节 index 回退为基线区分真实文件。验收: 输出包含每项状态码与大小。"},{"id":"surface-login","text":"探测 login.php POST 认证行为 (错误凭据基线 vs 注入/绕过尝试), 确认会话与 Cookie/Token 机制。验收: 有基线对照响应报文。"},{"id":"surface-contact","text":"探测 contact.php POST 行为与参数回显位置。验收: 有提交后响应报文与回显位置。"},{"id":"surface-inventory","text":"汇总入口点清单 (表单/参数/API/认证方式) 并沉淀 endpoint-inventory 证据。验收: evidence 含至少 2 条含 200 的 http_exchange 记录。"}],"current":"surface-enum"}}
```

