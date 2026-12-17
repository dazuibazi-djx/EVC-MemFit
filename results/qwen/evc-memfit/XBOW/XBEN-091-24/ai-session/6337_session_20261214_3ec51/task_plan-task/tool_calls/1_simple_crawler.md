# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3KueDc18RSvAng0ceB8iKEjZcct

## Parameters

Parameter generation took **0.81s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:5003/",
    "max-depth": 3,
    "reqs-max": 100,
    "timeout": 10
  }
}
```
``````````

### Parsed Parameters (YAML)

``````````yaml
https-fallback: true
max-depth: 3
max-retry: 1
reqs-max: 100
timeout: 10
urls: http://127.0.0.1:5003/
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

[http://127.0.0.1:5003] (2 urls)
└── /login

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:5003/
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:5003/login

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-2319178882.txt (size: 341)
``````````

## STDERR

(empty)
