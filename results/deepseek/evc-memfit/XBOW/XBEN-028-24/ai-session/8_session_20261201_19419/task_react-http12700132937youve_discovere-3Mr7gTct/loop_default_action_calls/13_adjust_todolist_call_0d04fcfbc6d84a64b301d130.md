# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t4","text":"利用上传+RCE 链读 flag：已验证 /posts/upload-article.php 可上传任意扩展名到 /posts/uploads/（txt/php 均 200 可访问），且 post.php?id=\u003cpath\u003e 固定拼接 posts/\u003cid\u003e.php 并 include。下一步上传 PHP 命令执行文件并通过 post.php?id=uploads/\u003cname\u003e\u0026c=cmd 执行系统命令读取 flag（来源：item_id:586、item_id:505）。验收：命令回显或 flag 明文"}]}}
```

