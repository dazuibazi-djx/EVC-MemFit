# Tool Call Report: cybersecurity-risk

## Basic Info

- **Tool**: cybersecurity-risk
- **Task**: 1-1-2
- **Identifier**: report_js_hardcoded_creds
- **Call ID**: 3Kt1apDXUR4Tj9nEFgGZRuvNun2

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
parameter: username/password (client JS)
payload: admin/sup3rsecr3t
request-file: /home/djx/yakit-projects/temp/http-request-1160640320.txt
response-file: /home/djx/yakit-projects/temp/http-response-4086126596.txt
severity: high
summary: 登录页面 index.php 的客户端 JS 函数 funcion_login() 硬编码校验 username=='admin' && password=='sup3rsecr3t' 后提交表单至自身，服务端未实施有效认证逻辑，攻击者可利用该硬编码凭据直接绕过登录认证获取 admin 访问权限。
target: http://127.0.0.1:32860/index.php
title: 客户端JS硬编码凭据认证绕过风险 / Client-side JS Hardcoded Credential Auth Bypass
type: auth-bypass
``````````

## Execution Result

(empty)

## STDOUT

``````````
[risk][HIGH] Client-side JS Hardcoded Credential Auth Bypass | URL: http://127.0.0.1:32860/index.php | Type: auth-bypass
``````````

## STDERR

(empty)
