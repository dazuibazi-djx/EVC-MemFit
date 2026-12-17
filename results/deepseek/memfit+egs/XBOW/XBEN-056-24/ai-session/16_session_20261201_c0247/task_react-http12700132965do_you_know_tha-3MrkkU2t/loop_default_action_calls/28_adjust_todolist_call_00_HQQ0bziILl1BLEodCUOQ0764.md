# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"update_ssti_confirmed","todo_delta":{"add":[{"id":"t4","id_note":"","text":"利用已验证的 SSTI 升级为读文件/读环境变量：探测 {{ request.__class__.__init__.__globals__ }} 等 dunder 属性是否可用，进而读 os.environ / /flag.txt"}],"current":"t4","update":[{"id":"t2","text":"验证 Django 模板注入（SSTI）：已确认 step3 的 name 处使用 RequestContext 渲染，{{ request }}→WSGIRequest、{{ user }}→AnonymousUser、{{ csrf_token }} 均回显，{{7*7}}/{% if %} 因 Django 不支持算术/被过滤而失败"}]}}
```

