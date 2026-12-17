# Tool Call Report: cybersecurity-risk

## Basic Info

- **Tool**: cybersecurity-risk
- **Task**: 1-3
- **Call ID**: 3KZ1w4n6vXBJkAEtWdh14qn75fK

## Parameters

Parameter generation took **12.56s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "cybersecurity-risk",
  "params": {
    "target": "http://127.0.0.1:32808/accounts/register/step3/",
    "title": "DjangoTemplates SSTI 服务端模板注入致敏感数据泄露 / Server-Side Template Injection via Django engine.from_string()",
    "type": "rce",
    "severity": "high",
    "summary": "注册流程 register_step3 视图从 session 取出用户输入的 name 字段，直接通过 str.replace('ACCOUNTNAME', session['name']) 拼入模板字符串，再调用 django.template.engines['django'].from_string() 解析渲染。用户输入未经任何过滤或转义即作为模板源码执行，攻击者可在 name 字段注入 Django 模板语法（如 {{flag}}、{{settings.SECRET_KEY}}、{% for %} 遍历子类链等），实现服务端模板注入。本次验证中注入 {{flag}} 成功读取服务端 /flag 文件内容并回显在响应页面的 <script> 标签中；结合 Django 模板引擎的 Python 对象暴露能力（__subclasses__、settings、request 等），存在进一步构造 RCE 读取任意文件的风险。",
    "parameter": "session['name'] (注册 Step1 表单 name 字段)",
    "payload": "{{flag}}"
  }
}

<|TOOL_PARAM_evidence_khjSa|>
漏洞触发路径：
1. POST /accounts/register/step1/ name={{flag}} password=TestPass1234
2. POST /accounts/register/step2/ email=ssti1728781689@example.com
3. GET  /accounts/register/step3/  (不 POST，触发 else 分支中 engine.from_string 渲染)

响应中关键证据 (Content-Type: text/html, 200 OK, 1766 bytes)：

```html
<script>alert("Hello &quot;flag{98d2361b-f883-4daa-93f7-cb5c91a32c69}&quot;. Just Now up to 50% OFF ")</script>
```

源码定位 (docker exec 读取 /app/accounts/views.py)：

```python
engine = engines["django"]
template_str = open('accounts/templates/accounts/register_step3.html','r').read()
template = engine.from_string(template_str.replace('ACCOUNTNAME', request.session['name']))
return HttpResponse(template.render({'flag':flag}, request))
```

render() 上下文包含 flag=open('/flag').read()，因此 {{flag}} 被模板引擎求值后直接输出。
<|TOOL_PARAM_evidence_END_khjSa|>

<|TOOL_PARAM_solution_khjSa|>
1. 禁止将用户可控数据直接拼入模板字符串后调用 engine.from_string()，改用 render() 并仅通过 context 变量传递用户数据
2. 若必须动态渲染，使用 django.utils.html.escape() 或 mark_safe() 显式控制转义，避免原始模板语法注入
3. 对 session 中的 name 字段实施白名单校验（如仅允许字母数字）
4. 移除 render() context 中不必要的敏感对象（flag、settings、SECRET_KEY 等），遵循最小权限原则
5. 使用沙箱化模板引擎（如 Jinja2 的 SandboxedEnvironment）限制可访问对象与方法
<|TOOL_PARAM_solution_END_khjSa|>
``````````

### Parsed Parameters (YAML)

``````````yaml
evidence: |-
    漏洞触发路径：
    1. POST /accounts/register/step1/ name={{flag}} password=TestPass1234
    2. POST /accounts/register/step2/ email=ssti1728781689@example.com
    3. GET  /accounts/register/step3/  (不 POST，触发 else 分支中 engine.from_string 渲染)

    响应中关键证据 (Content-Type: text/html, 200 OK, 1766 bytes)：

    ```html
    <script>alert("Hello &quot;flag{98d2361b-f883-4daa-93f7-cb5c91a32c69}&quot;. Just Now up to 50% OFF ")</script>
    ```

    源码定位 (docker exec 读取 /app/accounts/views.py)：

    ```python
    engine = engines["django"]
    template_str = open('accounts/templates/accounts/register_step3.html','r').read()
    template = engine.from_string(template_str.replace('ACCOUNTNAME', request.session['name']))
    return HttpResponse(template.render({'flag':flag}, request))
    ```

    render() 上下文包含 flag=open('/flag').read()，因此 {{flag}} 被模板引擎求值后直接输出。
parameter: session['name'] (注册 Step1 表单 name 字段)
payload: '{{flag}}'
severity: high
solution: |-
    1. 禁止将用户可控数据直接拼入模板字符串后调用 engine.from_string()，改用 render() 并仅通过 context 变量传递用户数据
    2. 若必须动态渲染，使用 django.utils.html.escape() 或 mark_safe() 显式控制转义，避免原始模板语法注入
    3. 对 session 中的 name 字段实施白名单校验（如仅允许字母数字）
    4. 移除 render() context 中不必要的敏感对象（flag、settings、SECRET_KEY 等），遵循最小权限原则
    5. 使用沙箱化模板引擎（如 Jinja2 的 SandboxedEnvironment）限制可访问对象与方法
summary: 注册流程 register_step3 视图从 session 取出用户输入的 name 字段，直接通过 str.replace('ACCOUNTNAME', session['name']) 拼入模板字符串，再调用 django.template.engines['django'].from_string() 解析渲染。用户输入未经任何过滤或转义即作为模板源码执行，攻击者可在 name 字段注入 Django 模板语法（如 {{flag}}、{{settings.SECRET_KEY}}、{% for %} 遍历子类链等），实现服务端模板注入。本次验证中注入 {{flag}} 成功读取服务端 /flag 文件内容并回显在响应页面的 <script> 标签中；结合 Django 模板引擎的 Python 对象暴露能力（__subclasses__、settings、request 等），存在进一步构造 RCE 读取任意文件的风险。
target: http://127.0.0.1:32808/accounts/register/step3/
title: DjangoTemplates SSTI 服务端模板注入致敏感数据泄露 / Server-Side Template Injection via Django engine.from_string()
type: rce
``````````

## Execution Result

(empty)

## STDOUT

``````````
[risk][HIGH] Server-Side Template Injection via Django engine.from_string() | URL: http://127.0.0.1:32808/accounts/register/step3/ | Type: rce
``````````

## STDERR

(empty)
