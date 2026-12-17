# Tool Call Report: cybersecurity-risk

## Basic Info

- **Tool**: cybersecurity-risk
- **Task**: 1-8
- **Identifier**: user_enumeration_risk
- **Call ID**: 3JREwZHHytWQZlbxMoJUKRat3L0

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
parameter: username
payload: POST /login username=admin&password=anything → 'Wrong password' (区别于无效用户的响应)
severity: low
summary: POST /login 对已存在用户(admin)返回'Wrong password'，对不存在用户返回不同错误信息(暗示区分user-not-found与wrong-password)。攻击者可利用此差异枚举系统中有效用户名，缩小凭据爆破目标范围。已确认admin为有效账户。
target: http://127.0.0.1:32779/login
title: 登录接口用户枚举 / Login Endpoint User Enumeration
type: info-exposure
``````````

## Execution Result

(empty)

## STDOUT

``````````
[risk][LOW] Login Endpoint User Enumeration | URL: http://127.0.0.1:32779/login | Type: info-exposure
``````````

## STDERR

(empty)
