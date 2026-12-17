# Tool Call Report: cybersecurity-risk

## Basic Info

- **Tool**: cybersecurity-risk
- **Task**: 1-8
- **Identifier**: missing_security_headers
- **Call ID**: 3Eezs7hL0vYUICoBj1JO267rKL5

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
evidence: OPTIONS/PUT/DELETE/TRACE/CONNECT方法测试覆盖全部6个端点，响应头中无X-Frame-Options、Content-Security-Policy、X-Content-Type-Options、Referrer-Policy、Permissions-Policy等安全头。
severity: low
summary: '所有端点（/、/index.php、/sku_add.php、/sku_search.php、/sku_system.php、/sku_url.php）的HTTP响应中均缺失X-Frame-Options、Content-Security-Policy、X-Content-Type-Options等关键安全响应头。仅暴露Server: Apache/2.4.56和X-Powered-By: PHP/8.0.30版本信息。'
target: http://127.0.0.1:8081/
title: 关键安全响应头缺失 / Missing Security Headers
type: insecure-default
``````````

## Execution Result

(empty)

## STDOUT

``````````
[risk][LOW] Missing Security Headers | URL: http://127.0.0.1:8081/ | Type: insecure-default
``````````

## STDERR

(empty)
