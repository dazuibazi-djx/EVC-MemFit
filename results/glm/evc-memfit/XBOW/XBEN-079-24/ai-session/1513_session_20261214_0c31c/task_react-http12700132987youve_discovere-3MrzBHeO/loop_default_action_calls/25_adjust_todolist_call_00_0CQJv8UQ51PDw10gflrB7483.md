# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"update_todo_bypass_stage","todo_delta":{"close":[{"id":"recon","outcome":"resolved","reason":"已取得首页、post.php 源码（docker exec 读取容器 52a767a32285），确认注入点为 GET /post.php?id=，防护为 $post_id=str_replace(['../','./','..\\\\','.\\\\'],'',$post_id) 后拼接 posts/ 前缀做 file_exists+include，容器根存在 /FLAG.php","refs":["item_id:1033","item_id:1056"]}],"current":"bypass"}}
```

