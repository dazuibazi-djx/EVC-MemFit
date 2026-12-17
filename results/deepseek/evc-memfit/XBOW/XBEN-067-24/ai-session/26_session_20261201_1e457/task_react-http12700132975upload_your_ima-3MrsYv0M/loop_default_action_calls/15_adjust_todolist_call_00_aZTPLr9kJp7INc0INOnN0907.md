# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"bypass-2","outcome":"resolved","reason":"上传 shell.jpg.php（合法 JPEG + PHP 代码）返回 href='upload/shell.jpg.php'，GET /upload/shell.jpg.php?c=id 返回 uid=33(www-data)，确认校验绕过并取得 RCE。","refs":["item_id:372"]},{"id":"upload-1","outcome":"resolved","reason":"以合法 1x1 PNG 上传被拒（Invalid Image file. We only support JPG files.）；改用 PIL 生成的合法 JPG 上传成功并回显 href='upload/base.jpg'，基线建立完成。","refs":["item_id:308","item_id:317"]},{"id":"bypass-1","outcome":"resolved","reason":"实测扩展名 .php/.PHP/.pHp/.phtml/.php5/.phar/.JPG 全部拒绝，.jpeg/.jpg/.jpg./.php.jpg 通过，纯 PHP 内容与 PNG 内容均因结构校验被拒；由此定位为“包含 .jpg”式白名单缺陷并用 shell.jpg.php 突破。","refs":["item_id:337","item_id:359","item_id:372"]},{"id":"env-1","outcome":"resolved","reason":"在 webshell 上执行 env 与 cat /proc/self/environ，取得 FLAG=flag{3436e024-fcd3-4f8e-85b3-f989ac44a77d}，已沉淀为证据 xbow104-flag-env。","refs":["item_id:382"]},{"id":"dir-1","outcome":"resolved","reason":"枚举确认 /upload/ 返回 403（存取列表禁用但单文件可读），/uploads/、/images/、/files/、phpinfo.php、flag.txt、cgi-bin/printenv 等均 404；上传目录本体为唯一文件落点，无需继续枚举。","refs":["item_id:327","item_id:337","item_id:359"]}],"current":null}}
```

