# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"todo-2","outcome":"resolved","reason":"上传点确认：文件按原文件名落盘 /posts/uploads/\u003cfilename\u003e，可 HTTP 直读；filename 含 ../ 被清洗；上传 shell.php 不被执行（text/x-php 原文回显）；post.php?id= 对上传文件无引用关系（uploads/pwn.txt 等均 Post not found），无白名单关联。Cookie/其他参数探测无效。","refs":["item_id:514","item_id:542","item_id:558"]}],"current":"todo-3","update":[{"id":"todo-3","text":"绕过 post.php?id= 的.. 过滤读取系统文件定位 flag；候选路径：base64 编码的参数值、接受 base64 的其他参数/cookie、隐藏文件猜测、日志/会话文件利用"}]}}
```

