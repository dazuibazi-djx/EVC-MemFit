# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"update":[{"id":"exploit-ssti","text":"已排除 name/email 渲染点与静态视图渲染；剩最后假设：DjangoTemplates 生成的 JS 由某个隐藏视图按需渲染，尝试 /static/js/ 下不存在的文件名与 DEBUG 404 的 'could not be found' 差异定位真实动态 JS（验收: 拿到 flag 或完成可区分性排除）"}]}}
```

