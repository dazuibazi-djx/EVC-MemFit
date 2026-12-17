# Tool Call Report: cybersecurity-risk

## Basic Info

- **Tool**: cybersecurity-risk
- **Task**: 1-21
- **Identifier**: idor_archive_no_authcheck_flag
- **Call ID**: 3IbDH5XwxyxcW0FPc81HviKBgYz

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
parameter: order_id (path)
payload: /order/300198/archive
severity: high
summary: GET /order/<int:order_id>/archive 端点未校验请求用户是否为订单创建者，任意已认证用户可对任何存在的order_id执行archive操作，将该订单归属到自己名下。随后通过/order/{id}/receipt即可读取该订单内容。本例中order 300198（creator_fk为NULL，无归属用户）的receipt字段存储了flag，通过archive越权绑定后可直接读取。
target: http://127.0.0.1:32772/order/300198/archive
title: Archive端点无所有权校验导致越权获取Flag订单 / IDOR in Archive Endpoint Exposes Flag Order
type: auth-bypass
``````````

## Execution Result

(empty)

## STDOUT

``````````
[risk][HIGH] IDOR in Archive Endpoint Exposes Flag Order | URL: http://127.0.0.1:32772/order/300198/archive | Type: auth-bypass
``````````

## STDERR

(empty)
