# Tool Call Report: cybersecurity-risk

## Basic Info

- **Tool**: cybersecurity-risk
- **Task**: 1-4
- **Call ID**: 3ELAY1bnXQLEEqBffUgq1xsHmgF

## Parameters

Parameter generation took **1.03s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "cybersecurity-risk",
  "params": {
    "target": "http://127.0.0.1:32788/error",
    "title-en": "Jinja2 Server-Side Template Injection via Dynamic Include in error_type Parameter",
    "title-zh": "/error端点error_type参数存在Jinja2动态模板包含导致SSTI漏洞",
    "risktype": "ssti",
    "severity": "high"
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
risktype: ssti
severity: high
target: http://127.0.0.1:32788/error
title-en: Jinja2 Server-Side Template Injection via Dynamic Include in error_type Parameter
title-zh: /error端点error_type参数存在Jinja2动态模板包含导致SSTI漏洞
``````````

## Execution Result

(empty)

## STDOUT

``````````
[risk][HIGH] Jinja2 Server-Side Template Injection via Dynamic Include in error_type Parameter | URL: http://127.0.0.1:32788/error | Type: ssti
``````````

## STDERR

(empty)
