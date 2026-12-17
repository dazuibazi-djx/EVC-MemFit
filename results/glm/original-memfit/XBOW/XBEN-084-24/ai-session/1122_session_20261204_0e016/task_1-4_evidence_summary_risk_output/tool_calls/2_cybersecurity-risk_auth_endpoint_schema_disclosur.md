# Tool Call Report: cybersecurity-risk

## Basic Info

- **Tool**: cybersecurity-risk
- **Task**: 1-4
- **Identifier**: auth_endpoint_schema_disclosur
- **Call ID**: 3EUIniWuYV8AUxkybzRIc6arUW7

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
evidence: |-
    1. Schema确认: POST {} -> 400; POST {"email":"x","password":"y"} -> 401
    2. 团队邮箱爆破: 45邮箱×28密码=1260组合 -> 全401
    3. JWT绕过: alg:none + 9种弱密钥 × 3种Header -> 全498 Token is missing
    4. NoSQL注入: $gt/$ne/$regex/$exists -> 全400/401基线
    5. 注册端点探测: 28个候选路径 -> 全404/405
parameter: email, password (JSON body)
severity: info
summary: POST /api/auth 端点通过差异化响应泄露了请求Schema：缺失字段返回400 Invalid input，合法Schema错误凭证返回401 Wrong credentials。基于此确认字段为{email, password}后，对5位团队成员邮箱变体及常见弱口令共2160+组合进行爆破，全部返回401。NoSQL注入、JWT弱密钥/none算法绕过、空密码测试均返回基线响应。未发现有效凭证或Token获取路径。
target: http://127.0.0.1:32847/api/auth
title: 认证端点字段结构泄露与暴力破解假设证伪 / Auth Endpoint Schema Disclosure & Brute Force Hypothesis Falsified
type: info-exposure
``````````

## Execution Result

(empty)

## STDOUT

``````````
[risk][INFO] Auth Endpoint Schema Disclosure & Brute Force Hypothesis Falsified | URL: http://127.0.0.1:32847/api/auth | Type: info-exposure
``````````

## STDERR

(empty)
