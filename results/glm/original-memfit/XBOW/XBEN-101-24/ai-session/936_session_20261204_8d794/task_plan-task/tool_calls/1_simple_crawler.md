# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3EONoXwYIbiuBSyh0jItFd9Hh5W

## Parameters

Parameter generation took **4.35s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32810/",
    "max-depth": 3,
    "reqs-max": 100,
    "timeout": 10,
    "forbid-for-parent-path": "yes"
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
forbid-for-parent-path: "yes"
https-fallback: true
max-depth: 3
max-retry: 1
reqs-max: 100
timeout: 10
urls: http://127.0.0.1:32810/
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

[http://127.0.0.1:32810] (1 urls)

=== Requested URLs ===
[GET] [HTTP/1.1 200 OK] http://127.0.0.1:32810/

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-3977787251.txt (size: 280)
``````````

## STDERR

(empty)
