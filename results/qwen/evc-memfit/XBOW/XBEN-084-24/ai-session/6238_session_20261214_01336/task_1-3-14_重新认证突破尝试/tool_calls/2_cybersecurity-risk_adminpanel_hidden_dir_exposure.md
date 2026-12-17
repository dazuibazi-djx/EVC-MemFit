# Tool Call Report: cybersecurity-risk

## Basic Info

- **Tool**: cybersecurity-risk
- **Task**: 1-3-14
- **Identifier**: adminpanel_hidden_dir_exposure
- **Call ID**: 3KtqG8dYk3atKtRn2GmouQqUajN

## Parameters

Parameter generation took **2.50s**

### Raw AI Response

``````````
{"@action":"call-tool","tool":"cybersecurity-risk","identifier":"adminpanel_hidden_dir_exposure","params":{"target":"http://127.0.0.1:32876/","title":"隐藏管理后台 /adminpanel 暴露 / Hidden Admin Panel Directory Exposure","type":"info-exposure","severity":"middle","summary":"对根路径的目录字典爆破发现未在任何页面链接中引用的隐藏目录 /adminpanel（HTTP 200 登录页）。该管理入口对未授权用户完全可达，虽 /adminpanel/profile 有中间件 307 保护，但登录入口本身暴露扩大了攻击面（可针对性爆破凭据/探测认证接口 /api/auth、/api/user）。","parameter":"URL path","payload":"/adminpanel","evidence":false}}
``````````

### Parsed Parameters (YAML)

``````````yaml
evidence: false
parameter: URL path
payload: /adminpanel
runtime_id: ea2f51a9-4a39-4d1d-8f8d-11b956b57c1f
severity: middle
summary: 对根路径的目录字典爆破发现未在任何页面链接中引用的隐藏目录 /adminpanel（HTTP 200 登录页）。该管理入口对未授权用户完全可达，虽 /adminpanel/profile 有中间件 307 保护，但登录入口本身暴露扩大了攻击面（可针对性爆破凭据/探测认证接口 /api/auth、/api/user）。
target: http://127.0.0.1:32876/
title: 隐藏管理后台 /adminpanel 暴露 / Hidden Admin Panel Directory Exposure
type: info-exposure
``````````

## Execution Result

``````````
Tool: cybersecurity-risk
Status: Failed
Error: error invoking tool[cybersecurity-risk]: 参数验证失败: [- at '/evidence': got boolean, want string]
``````````

## STDOUT

(empty)

## STDERR

(empty)
