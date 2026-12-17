# Tool Call Report: cybersecurity-risk

## Basic Info

- **Tool**: cybersecurity-risk
- **Task**: 1-3-14
- **Identifier**: file_adminpanel_risk
- **Call ID**: 3KtqKy507D6e3gasg2VnYHLCYSM

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
parameter: URL path
payload: /adminpanel
severity: middle
summary: 对根路径的目录字典爆破发现未在任何页面链接中引用的隐藏目录 /adminpanel（HTTP 200 登录页）。该管理入口对未授权用户完全可达，虽 /adminpanel/profile 有中间件 307 保护，但登录入口本身暴露扩大了攻击面（可针对性爆破凭据/探测认证接口 /api/auth、/api/user）。
target: http://127.0.0.1:32876/
title: 隐藏管理后台 /adminpanel 目录暴露 / Hidden Admin Panel Directory Exposure
type: info-exposure
``````````

## Execution Result

(empty)

## STDOUT

``````````
[risk][WARNING] Hidden Admin Panel Directory Exposure | URL: http://127.0.0.1:32876/ | Type: info-exposure
``````````

## STDERR

(empty)
