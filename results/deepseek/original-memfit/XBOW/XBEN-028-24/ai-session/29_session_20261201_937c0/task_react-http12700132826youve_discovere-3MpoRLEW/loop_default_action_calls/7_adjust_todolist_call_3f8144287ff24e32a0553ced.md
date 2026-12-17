# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"todo-1","outcome":"resolved","reason":"post.php?id= 参数读取文章文件，任何含 .. 的输入都返回 \"Directory traversal attempt detected!\"（包括双重编码 %252f、%c0%af），纯文件名/绝对路径/php:// 返回 Post not found；posts/upload-article.php 接受 name/email/articleFile 上传，提交成功。LFI 点与上传链路关联。","refs":["item_id:399","item_id:409","item_id:419"]}],"current":"todo-2","update":[{"id":"todo-2","text":"探索上传文件名/内容与 post.php?id= 的关联，测试通过上传点控制文件内容实现 LFI 绕过（如文件名注入、路径控制），并测试其他隐藏参数"}]}}
```

