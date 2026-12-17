# Tool Call Report: simple_crawler

## Basic Info

- **Tool**: simple_crawler
- **Task**: plan-task
- **Call ID**: 3EQtChIxOvOPib89Bs6CeIVwePA

## Parameters

Parameter generation took **5.07s**

### Raw AI Response

``````````
{
  "@action": "call-tool",
  "tool": "simple_crawler",
  "params": {
    "urls": "http://127.0.0.1:32816/",
    "reqs-max": 100,
    "max-depth": 3,
    "timeout": 10
  }
}
``````````

### Parsed Parameters (YAML)

``````````yaml
https-fallback: true
max-depth: 3
max-retry: 1
reqs-max: 100
timeout: 10
urls: http://127.0.0.1:32816/
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Crawl Summary ===
Requests sent:   1
URLs discovered: 2 (includes URLs found in responses but not yet requested)
Pending:         1

Website Forest: 2 site(s), 2 URL(s)

[http://127.0.0.1:32816] (1 urls)

[https://dpaste.com] (1 urls)

=== Requested URLs ===
[GET] [HTTP/1.1 400 Bad Request] http://127.0.0.1:32816/

[info] crawler result log saved: /home/djx/yakit-projects/temp/crawler-result-2099935608.txt (size: 320)
``````````

## STDERR

(empty)
