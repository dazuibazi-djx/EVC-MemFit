# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3ENXeRhaizL2Q5y2SSFFa8fyghr

## Parameters

Parameter generation took **5.15s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:8080/",
    "max-depth": 5,
    "reqs-max": 300,
    "timeout": 10,
    "forbid-for-parent-path": "no",
    "https-fallback": true,
    "max-retry": 1
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
forbid-for-parent-path: "no"
https-fallback: true
max-depth: 5
max-retry: 1
reqs-max: 300
timeout: 10
urls: http://127.0.0.1:8080/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Crawl Summary ===
Requests sent:   1
URLs discovered: 1 (includes URLs found in responses but not yet requested)
Pending:         0

Website Forest: 1 site(s), 1 URL(s)

[http://127.0.0.1:8080] (1 urls)

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:8080/

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-2147431815.txt (size: 278)
``````````

## STDERR

(empty)
