# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t4","text":"利用 /update_profile 的 image_profile 文件上传将含 Jinja 表达式(.html/.png 后缀)的文件写入 static 目录, 再用 /error?error_type=\u003c上传文件名\u003e 动态包含触发 SSTI。验收: 上传文件中 {{7*7}} 被渲染为 49 或回显命令输出。"}],"close":[{"id":"t1","outcome":"resolved","reason":"已拿到首页/登录/个人页/贷款页 HTML 与响应头: Apache 2.4.67 + Flask 会话, 路由 /login /home /profile /update_profile /loan_details /total_loan_payments /error; error_type 参数用于从 static 目录动态加载模板 (证据: 穿越返回 400 'Trying to load a template located ouside the static directory.')."},{"id":"t2","outcome":"dismissed","reason":"直接对 error_message 注入 {{7*7}} 与普通文本返回完全相同的 2031 字节内容, error_message 未参与渲染; error_type 注入 {{7*7}} 返回 500 而非求值。单一参数直注入路径已否定, 但 error_type 是静态目录内的动态 Jinja 模板加载, 攻击面转为文件上传后包含。"}]}}
```

