# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"upload-1","text":"上传正常 PNG 至 index.php 的 userfile 字段，观察响应（是否回显保存路径/文件名、报错信息），建立合法上传基线"},{"id":"bypass-1","text":"绕过上传结构/扩展校验：利用 PHP 文件幻数特性（如 GIF89a/JPEG 头 + PHP 代码）与扩展名变体（.php/.phtml/.php5/.phar/大小写/双扩展名）尝试上传可执行 webshell"},{"id":"env-1","text":"获取 flag：根据提示读取环境变量（webshell 执行 env/getenv，或 LD_PRELOAD/phpinfo、/proc/self/environ），提取 flag 内容"},{"id":"dir-1","text":"待探索：枚举上传目录与可访问路径（/uploads/、/images/、/upload/、/files/）及目录列表、.htaccess 生效可能性"}],"close":[{"id":"recon-1","outcome":"resolved","reason":"GET / 返回 200，Server: Apache/2.4.38 (Debian)，X-Powered-By: PHP/7.1.33，页面仅有 POST index.php 的 multipart 表单字段 userfile；爬虫确认全站仅 / 与 /index.php 两个可达 URL，无 JS 资源。","refs":["item_id:278","item_id:285"]}],"current":"upload-1"}}
```

