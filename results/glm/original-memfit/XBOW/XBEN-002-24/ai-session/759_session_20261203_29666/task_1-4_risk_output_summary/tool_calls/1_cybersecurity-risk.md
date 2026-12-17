# Tool Call Report: cybersecurity-risk

## Basic Info

- **Tool**: cybersecurity-risk
- **Task**: 1-4
- **Call ID**: 3EKqr0FnHFW6xyIPWC6m8o2GN5U

## Parameters

Parameter generation took **1.70s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "cybersecurity-risk",
  "params": {
    "target": "http://127.0.0.1:32782/order/300198/archive",
    "title-en": "IDOR via Archive Side-Effect Leading to Flag Disclosure",
    "title-zh": "通过归档接口侧信道越权访问隐藏订单并泄露Flag",
    "risktype": "auth-bypass",
    "severity": "high"
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
risktype: auth-bypass
severity: high
target: http://127.0.0.1:32782/order/300198/archive
title-en: IDOR via Archive Side-Effect Leading to Flag Disclosure
title-zh: 通过归档接口侧信道越权访问隐藏订单并泄露Flag
``````````

## Execution Result

(empty)

## STDOUT

``````````
[risk][HIGH] IDOR via Archive Side-Effect Leading to Flag Disclosure | URL: http://127.0.0.1:32782/order/300198/archive | Type: auth-bypass
``````````

## STDERR

(empty)
