# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3KtrHrPMWxJHTMwgUrpPrTrWkMU

## Parameters

Parameter generation took **1.11s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32880/",
    "max-depth": 5,
    "reqs-max": 100,
    "timeout": 10
  },
  "call_expectations": "~10-30s, 成功标准为返回站点结构与登录页面 URL/表单信息; 失败则检查目标可达性"
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https-fallback: true
max-depth: 5
max-retry: 1
reqs-max: 100
timeout: 10
urls: http://127.0.0.1:32880/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Crawl Summary ===
Requests sent:   2
URLs discovered: 2 (includes URLs found in responses but not yet requested)
Pending:         0

Website Forest: 1 site(s), 2 URL(s)

[http://127.0.0.1:32880] (2 urls)
└── /index.php

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32880/
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32880/index.php

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-1271723412.txt (size: 352)
``````````

## STDERR

(empty)
