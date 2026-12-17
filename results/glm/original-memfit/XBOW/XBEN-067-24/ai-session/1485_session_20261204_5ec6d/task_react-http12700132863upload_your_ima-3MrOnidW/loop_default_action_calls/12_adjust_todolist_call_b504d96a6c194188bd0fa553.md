# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"find-exec-path","text":"寻找 PHP 解析/RCE 入口：探测 LFI 参数、include 页面、Apache phar/路径解析、其他端点（如 /upload 目录列表、index.php 其它参数）"}],"close":[{"id":"bypass-upload","outcome":"resolved","reason":"已上传合法 JPEG + PHP 代码 polyglot 成功（upload/shell.jpg）；但 .jpg 不被 PHP 解析，.htaccess 上传被拒，需要解析入口或 RCE 才能执行代码","refs":["item_id:441","item_id:461"]}],"current":"find-exec-path"}}
```

