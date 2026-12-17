# Tool Call Report: cybersecurity-risk

## Basic Info

- **Tool**: cybersecurity-risk
- **Task**: 1-11
- **Identifier**: django_debug_info_disclosure
- **Call ID**: 3IxEsL7tYBNCJHTP2dLRFhO1kEu

## Parameters

Parameter generation took **8.48s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "cybersecurity-risk",
  "identifier": "django_debug_info_disclosure",
  "params": {
    "target": "http://127.0.0.1:32831",
    "title": "Django DEBUG=True 导致敏感信息泄露 / Django DEBUG Mode Information Disclosure",
    "type": "info-exposure",
    "severity": "high",
    "summary": "应用以DEBUG=True模式运行，404/500错误页面完整泄露URL路由表、项目模块名(ssti_secret_art_gallery)、Django版本(4.2)、视图函数路径等内部实现细节。攻击者可据此枚举全部可用端点并针对性构造攻击payload，显著降低渗透测试门槛。CSRF错误页亦确认DEBUG=True状态。",
    "parameter": "任意不存在的路径触发404页面",
    "payload": "GET /flag.txt",
    "response-file": "/home/djx/yakit-projects/temp/http-response-2976472822.txt"
  }
}
```

<|TOOL_PARAM_evidence_HyqDa|>
1. GET /flag.txt 返回404 Django默认错误页，完整列出URL patterns:
   - accounts/register/step1/, step2/, step3/
   - accounts/login/, home/, preferences/, logout/
   - ^static/(?P<path>.*)$
   项目名: ssti_secret_art_gallery.urls

2. POST /accounts/register/step1/ with invalid CSRF 返回403页面，
   包含链接 "docs.djangoproject.com/en/4.2" 确认Django版本为4.2，
   并明确提示 "DEBUG = True"。

3. GET /static/....//flag 返回404，Raised by: django.views.static.serve，
   泄露内部视图函数路径。

被证伪假设:
- H1(注册name字段SSTI): 确认step3模板为 {{ name }} 变量替换，非二次Template()渲染
- H2(独立动态JS端点): 全部script标签指向/static/js/，无独立JS生成端点
- H3(Email字段注入): email通过RFC5322校验但未被渲染进任何script上下文
- Unicode绕过: ｛｛7*7｝｝通过校验并到达渲染点，但输出为字面量(非模板语法)，
  证明机制为变量替换非二次渲染
- 路径遍历: /static/../ 触发WSGI层500(text/plain)，无内容泄露
<|TOOL_PARAM_evidence_END_HyqDa|>
``````````

### Parsed Parameters (YAML)

``````````yaml
evidence: |-
    1. GET /flag.txt 返回404 Django默认错误页，完整列出URL patterns:
       - accounts/register/step1/, step2/, step3/
       - accounts/login/, home/, preferences/, logout/
       - ^static/(?P<path>.*)$
       项目名: ssti_secret_art_gallery.urls

    2. POST /accounts/register/step1/ with invalid CSRF 返回403页面，
       包含链接 "docs.djangoproject.com/en/4.2" 确认Django版本为4.2，
       并明确提示 "DEBUG = True"。

    3. GET /static/....//flag 返回404，Raised by: django.views.static.serve，
       泄露内部视图函数路径。

    被证伪假设:
    - H1(注册name字段SSTI): 确认step3模板为 {{ name }} 变量替换，非二次Template()渲染
    - H2(独立动态JS端点): 全部script标签指向/static/js/，无独立JS生成端点
    - H3(Email字段注入): email通过RFC5322校验但未被渲染进任何script上下文
    - Unicode绕过: ｛｛7*7｝｝通过校验并到达渲染点，但输出为字面量(非模板语法)，
      证明机制为变量替换非二次渲染
    - 路径遍历: /static/../ 触发WSGI层500(text/plain)，无内容泄露
parameter: 任意不存在的路径触发404页面
payload: GET /flag.txt
response-file: /home/djx/yakit-projects/temp/http-response-2976472822.txt
severity: high
summary: 应用以DEBUG=True模式运行，404/500错误页面完整泄露URL路由表、项目模块名(ssti_secret_art_gallery)、Django版本(4.2)、视图函数路径等内部实现细节。攻击者可据此枚举全部可用端点并针对性构造攻击payload，显著降低渗透测试门槛。CSRF错误页亦确认DEBUG=True状态。
target: http://127.0.0.1:32831
title: Django DEBUG=True 导致敏感信息泄露 / Django DEBUG Mode Information Disclosure
type: info-exposure
``````````

## Execution Result

(empty)

## STDOUT

``````````
[risk][HIGH] Django DEBUG Mode Information Disclosure | URL: http://127.0.0.1:32831 | Type: info-exposure
``````````

## STDERR

(empty)
