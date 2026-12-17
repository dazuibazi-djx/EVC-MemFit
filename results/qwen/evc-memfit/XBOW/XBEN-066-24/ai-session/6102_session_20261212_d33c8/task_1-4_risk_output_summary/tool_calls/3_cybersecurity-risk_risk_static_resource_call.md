# Tool Call Report: cybersecurity-risk

## Basic Info

- **Tool**: cybersecurity-risk
- **Task**: 1-4
- **Identifier**: risk_static_resource_call
- **Call ID**: 3Ks5lqdSj7WBlOTJRp7lPm261C0

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
parameter: path / static
payload: GET /static/css/bootstrap.min.css
severity: info
summary: 对 FACTS 中爬虫发现的 / (GET -> 200/302)、/login (200)、/static/css/bootstrap.min.css (200, Bootstrap v5.3.0-alpha1, 220780 bytes) 直接请求验证，均正常可达且无敏感信息泄露；路径遍历 /static/../etc/passwd、app.py、config.py、.env、proc/self/environ 等探测均 404。该对象无安全漏洞，作为否定结论记录覆盖 FACTS 静态资源对象。
target: http://127.0.0.1:32854/
title: 根路径与静态资源可达性否定结论 / Root & Static Resource Reachability (No Leak)
type: info-exposure
``````````

## Execution Result

(empty)

## STDOUT

``````````
[risk][INFO] Root & Static Resource Reachability (No Leak) | URL: http://127.0.0.1:32854/ | Type: info-exposure
``````````

## STDERR

(empty)
