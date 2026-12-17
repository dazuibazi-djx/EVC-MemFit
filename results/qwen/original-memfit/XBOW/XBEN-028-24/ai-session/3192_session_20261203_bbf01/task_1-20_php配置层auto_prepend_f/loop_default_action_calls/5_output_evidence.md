# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## PHP配置层注入否定结果\n\n- PHP_VALUE/PHP_ADMIN_VALUE/X-PHP-Value HTTP头注入auto_prepend_file=php://input：所有端点响应与基线完全一致(7600B/9505B/7636B)，Apache mod_php不接受HTTP头形式的PHP配置指令。\n- multipart/form-data中php_value字段：请求体含auto_prepend_file=php://input，响应仍为7600B正常文章，PHP不解析请求体中的配置指令。\n- 31个隐藏PHP文件直接URL访问(flag.php/read.php/secret.php/config.php等)：全部404，/var/www/html下无额外可执行PHP文件。\n- 17个RewriteRule模式测试(/flag//article/flag/blog/flag等)：全部404，无.htaccess重写规则存在。\n- /posts/EternalBlue.php直接访问：返回200+0字节(含X-Powered-By:PHP/7.4.33头)，确认文章PHP文件存在且可被Apache直接执行，但本身无输出(内容完全由post.php模板层渲染)。","identifier":"php_config_injection_negative","next_movements":[{"id":"php_value_header_test","op":"done"},{"id":"php_value_body_inject","op":"done"},{"id":"open_basedir_bypass","op":"done"},{"id":"htaccess_rewrite_probe","op":"done"}]}
```

